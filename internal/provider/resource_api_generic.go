package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	verkada "github.com/taromurata/terraform-provider-verkada/internal/client"
)

// ==================== verkada_api_resource ====================
// Future-proof generic resource (like HashiCorp azapi_resource) that manages ANY current
// or future Verkada Command API endpoint on Day 0 without waiting for a provider release.

var (
	_ resource.Resource                = &apiGenericResource{}
	_ resource.ResourceWithConfigure   = &apiGenericResource{}
	_ resource.ResourceWithImportState = &apiGenericResource{}
)

type apiGenericResource struct {
	client *verkada.Client
}

type apiGenericResourceModel struct {
	ID                   types.String `tfsdk:"id"`
	Path                 types.String `tfsdk:"path"`
	CreateMethod         types.String `tfsdk:"create_method"`
	ReadPath             types.String `tfsdk:"read_path"`
	ReadMethod           types.String `tfsdk:"read_method"`
	UpdatePath           types.String `tfsdk:"update_path"`
	UpdateMethod         types.String `tfsdk:"update_method"`
	DeletePath           types.String `tfsdk:"delete_path"`
	DeleteMethod         types.String `tfsdk:"delete_method"`
	IDAttribute          types.String `tfsdk:"id_attribute"`
	Body                 types.String `tfsdk:"body"`
	QueryParams          types.Map    `tfsdk:"query_params"`
	UseAudioKey          types.Bool   `tfsdk:"use_audio_key"`
	IgnoreDrift          types.Bool   `tfsdk:"ignore_drift"`
	ResponseExportValues types.Map    `tfsdk:"response_export_values"`
	Output               types.Map    `tfsdk:"output"`
	ResponseJSON         types.String `tfsdk:"response_json"`
}

func NewAPIGenericResource() resource.Resource { return &apiGenericResource{} }

func (r *apiGenericResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_api_resource"
}

func (r *apiGenericResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Generic Day-0 resource for managing any current or future Verkada Command API endpoint without waiting for typed provider updates.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Identifier extracted from the create response (or the endpoint path for singleton resources).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"path": schema.StringAttribute{
				Required:      true,
				Description:   "API endpoint path used to create the resource (e.g. '/v2/cameras/helix/event_types' or any new Verkada endpoint).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"create_method": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("POST"),
				Description: "HTTP method for Create (POST, PUT, or PATCH). Defaults to POST.",
			},
			"read_path": schema.StringAttribute{
				Optional:    true,
				Description: "API path for Read (supports '{id}' substitution). Defaults to '<path>/{id}' when create_method is POST, or '<path>' when PUT.",
			},
			"read_method": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("GET"),
				Description: "HTTP method for Read. Set to '' to skip remote read for write-only endpoints.",
			},
			"update_path": schema.StringAttribute{
				Optional:    true,
				Description: "API path for Update (supports '{id}' substitution). Defaults to read_path.",
			},
			"update_method": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("PATCH"),
				Description: "HTTP method for Update (PATCH, PUT, POST). Defaults to PATCH.",
			},
			"delete_path": schema.StringAttribute{
				Optional:    true,
				Description: "API path for Delete (supports '{id}' substitution). Defaults to read_path.",
			},
			"delete_method": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("DELETE"),
				Description: "HTTP method for Delete. Set to '' if the Verkada endpoint has no DELETE method.",
			},
			"id_attribute": schema.StringAttribute{
				Optional:    true,
				Description: "Dot-separated JSON path to extract the resource ID from the create response (e.g. 'event_type_uid', 'data.id'). Auto-detects common '*_id'/'*_uid'/'id' fields when omitted.",
			},
			"body": schema.StringAttribute{
				Optional:    true,
				Description: "JSON-encoded request payload (typically built with jsonencode({...})).",
			},
			"query_params": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Optional query string parameters sent with requests.",
			},
			"use_audio_key": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Authenticate with audio_api_key instead of api_key.",
			},
			"ignore_drift": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "When true, Read refreshes response_json/output without reconciling body fields against the remote response.",
			},
			"response_export_values": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Map of output key -> JSON dot-path to extract from response_json into the output map.",
			},
			"output": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "Extracted values specified by response_export_values.",
			},
			"response_json": schema.StringAttribute{
				Computed:    true,
				Description: "Raw JSON response returned by the Verkada API.",
			},
		},
	}
}

func (r *apiGenericResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *apiGenericResource) resolvePath(override, basePath, createMethod, id string) string {
	if override != "" {
		return strings.ReplaceAll(override, "{id}", url.PathEscape(id))
	}
	if strings.EqualFold(createMethod, "PUT") || id == basePath || id == "" {
		return basePath
	}
	return strings.TrimRight(basePath, "/") + "/" + url.PathEscape(id)
}

func (r *apiGenericResource) queryMap(ctx context.Context, m types.Map) map[string]string {
	out := map[string]string{}
	if !m.IsNull() && !m.IsUnknown() {
		_ = m.ElementsAs(ctx, &out, false)
	}
	return out
}

func (r *apiGenericResource) extractOutputs(ctx context.Context, m *apiGenericResourceModel, respBytes []byte) {
	if len(respBytes) == 0 {
		m.ResponseJSON = types.StringValue("{}")
	} else {
		m.ResponseJSON = types.StringValue(normalizeJSON(respBytes))
	}
	exports := map[string]string{}
	if !m.ResponseExportValues.IsNull() && !m.ResponseExportValues.IsUnknown() {
		_ = m.ResponseExportValues.ElementsAs(ctx, &exports, false)
	}
	vals := map[string]string{}
	if len(exports) > 0 && len(respBytes) > 0 {
		var parsed any
		if json.Unmarshal(respBytes, &parsed) == nil {
			for k, dotPath := range exports {
				if v, ok := lookupJSONPath(parsed, dotPath); ok {
					vals[k] = stringifyJSONValue(v)
				}
			}
		}
	}
	mv, _ := types.MapValueFrom(ctx, types.StringType, vals)
	m.Output = mv
}

func (r *apiGenericResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan apiGenericResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var bodyBytes []byte
	if !plan.Body.IsNull() && strings.TrimSpace(plan.Body.ValueString()) != "" {
		bodyBytes = []byte(plan.Body.ValueString())
	}

	_, respBytes, err := r.client.DoRaw(
		ctx,
		plan.CreateMethod.ValueString(),
		plan.Path.ValueString(),
		r.queryMap(ctx, plan.QueryParams),
		bodyBytes,
		plan.UseAudioKey.ValueBool(),
	)
	if err != nil {
		resp.Diagnostics.AddError("Verkada API Create error", err.Error())
		return
	}

	id := extractResourceID(respBytes, plan.IDAttribute.ValueString(), plan.Path.ValueString())
	plan.ID = types.StringValue(id)
	r.extractOutputs(ctx, &plan, respBytes)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *apiGenericResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state apiGenericResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readMethod := state.ReadMethod.ValueString()
	if readMethod == "" {
		// Write-only endpoint: keep state as-is
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		return
	}

	readPath := r.resolvePath(state.ReadPath.ValueString(), state.Path.ValueString(), state.CreateMethod.ValueString(), state.ID.ValueString())
	_, respBytes, err := r.client.DoRaw(ctx, readMethod, readPath, r.queryMap(ctx, state.QueryParams), nil, state.UseAudioKey.ValueBool())
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Verkada API Read error", err.Error())
		return
	}

	r.extractOutputs(ctx, &state, respBytes)

	// Drift detection: project remote values back onto the keys managed in state.Body
	if !state.IgnoreDrift.ValueBool() && !state.Body.IsNull() && strings.TrimSpace(state.Body.ValueString()) != "" {
		if updatedBody, changed := reconcileBodyWithRemote(state.Body.ValueString(), respBytes); changed {
			state.Body = types.StringValue(updatedBody)
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *apiGenericResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state apiGenericResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateMethod := plan.UpdateMethod.ValueString()
	if updateMethod == "" {
		resp.Diagnostics.AddError("Update unsupported", "update_method is empty for this verkada_api_resource")
		return
	}

	var bodyBytes []byte
	if !plan.Body.IsNull() && strings.TrimSpace(plan.Body.ValueString()) != "" {
		bodyBytes = []byte(plan.Body.ValueString())
	}

	upPath := r.resolvePath(
		firstNonEmpty(plan.UpdatePath.ValueString(), plan.ReadPath.ValueString()),
		plan.Path.ValueString(),
		plan.CreateMethod.ValueString(),
		state.ID.ValueString(),
	)
	_, respBytes, err := r.client.DoRaw(ctx, updateMethod, upPath, r.queryMap(ctx, plan.QueryParams), bodyBytes, plan.UseAudioKey.ValueBool())
	if err != nil {
		resp.Diagnostics.AddError("Verkada API Update error", err.Error())
		return
	}

	plan.ID = state.ID
	r.extractOutputs(ctx, &plan, respBytes)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *apiGenericResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state apiGenericResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	delMethod := state.DeleteMethod.ValueString()
	if delMethod == "" {
		return
	}
	delPath := r.resolvePath(
		firstNonEmpty(state.DeletePath.ValueString(), state.ReadPath.ValueString()),
		state.Path.ValueString(),
		state.CreateMethod.ValueString(),
		state.ID.ValueString(),
	)
	if _, _, err := r.client.DoRaw(ctx, delMethod, delPath, r.queryMap(ctx, state.QueryParams), nil, state.UseAudioKey.ValueBool()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Verkada API Delete error", err.Error())
	}
}

func (r *apiGenericResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if strings.Contains(req.ID, "|") {
		parts := strings.SplitN(req.ID, "|", 2)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("path"), parts[0])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// ==================== data "verkada_api_request" ====================

type apiGenericDataSource struct {
	client *verkada.Client
}

type apiGenericDataModel struct {
	Path         types.String `tfsdk:"path"`
	Method       types.String `tfsdk:"method"`
	QueryParams  types.Map    `tfsdk:"query_params"`
	Body         types.String `tfsdk:"body"`
	Paginate     types.Bool   `tfsdk:"paginate"`
	UseAudioKey  types.Bool   `tfsdk:"use_audio_key"`
	ResponseJSON types.String `tfsdk:"response_json"`
	ItemCount    types.Int64  `tfsdk:"item_count"`
}

func NewAPIGenericDataSource() datasource.DataSource { return &apiGenericDataSource{} }

func (d *apiGenericDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_api_request"
}

func (d *apiGenericDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Generic Day-0 data source for calling any current or future Verkada Command API GET/POST read endpoint with optional automatic cursor pagination.",
		Attributes: map[string]dsschema.Attribute{
			"path": dsschema.StringAttribute{
				Required:    true,
				Description: "API endpoint path (e.g. '/v2/events', '/v2/cameras', or any newly added Verkada endpoint).",
			},
			"method": dsschema.StringAttribute{
				Optional:    true,
				Description: "HTTP method (default: 'GET'; also supports 'POST' for search endpoints).",
			},
			"query_params": dsschema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Optional query string parameters.",
			},
			"body": dsschema.StringAttribute{
				Optional:    true,
				Description: "Optional JSON request body (for POST search endpoints).",
			},
			"paginate": dsschema.BoolAttribute{
				Optional:    true,
				Description: "When true, automatically follows Verkada cursor pagination and merges the 'items' array.",
			},
			"use_audio_key": dsschema.BoolAttribute{
				Optional:    true,
				Description: "Authenticate with audio_api_key instead of api_key.",
			},
			"response_json": dsschema.StringAttribute{
				Computed:    true,
				Description: "JSON response body (parse in HCL with jsondecode()).",
			},
			"item_count": dsschema.Int64Attribute{
				Computed:    true,
				Description: "Number of items in the response 'items' array (0 if response is not a collection).",
			},
		},
	}
}

func (d *apiGenericDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		d.client = req.ProviderData.(*verkada.Client)
	}
}

func (d *apiGenericDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg apiGenericDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	method := cfg.Method.ValueString()
	if method == "" {
		method = "GET"
	}
	q := map[string]string{}
	if !cfg.QueryParams.IsNull() && !cfg.QueryParams.IsUnknown() {
		_ = cfg.QueryParams.ElementsAs(ctx, &q, false)
	}
	var bodyBytes []byte
	if !cfg.Body.IsNull() && strings.TrimSpace(cfg.Body.ValueString()) != "" {
		bodyBytes = []byte(cfg.Body.ValueString())
	}

	var respBytes []byte
	var count int
	var err error
	if cfg.Paginate.ValueBool() {
		respBytes, count, err = d.client.DoRawPaginated(ctx, method, cfg.Path.ValueString(), q, bodyBytes, cfg.UseAudioKey.ValueBool())
	} else {
		_, respBytes, err = d.client.DoRaw(ctx, method, cfg.Path.ValueString(), q, bodyBytes, cfg.UseAudioKey.ValueBool())
		if err == nil {
			var probe struct {
				Items []json.RawMessage `json:"items"`
			}
			if json.Unmarshal(respBytes, &probe) == nil {
				count = len(probe.Items)
			}
		}
	}
	if err != nil {
		resp.Diagnostics.AddError("Verkada API request failed", err.Error())
		return
	}

	cfg.ResponseJSON = types.StringValue(normalizeJSON(respBytes))
	cfg.ItemCount = types.Int64Value(int64(count))
	resp.Diagnostics.Append(resp.State.Set(ctx, &cfg)...)
}

// --- JSON Helper Utilities ---

func extractResourceID(respBytes []byte, idAttr, fallback string) string {
	var parsed any
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return fallback
	}
	if idAttr != "" {
		if v, ok := lookupJSONPath(parsed, idAttr); ok {
			if s := stringifyJSONValue(v); s != "" {
				return s
			}
		}
	}
	if m, ok := parsed.(map[string]any); ok {
		for _, cand := range []string{
			"id", "user_id", "group_id", "access_level_id", "calendar_id",
			"event_type_uid", "event_id", "person_id", "card_id", "guest_event_id",
			"door_exception_id", "exception_id", "access_schedule_event_id", "license_plate",
			"camera_id", "site_id", "device_id",
		} {
			if v, ok := m[cand]; ok {
				if s := stringifyJSONValue(v); s != "" {
					return s
				}
			}
		}
		for k, v := range m {
			if strings.HasSuffix(k, "_id") || strings.HasSuffix(k, "_uid") {
				if s := stringifyJSONValue(v); s != "" {
					return s
				}
			}
		}
	}
	return fallback
}

func lookupJSONPath(data any, dotPath string) (any, bool) {
	cur := data
	for _, part := range strings.Split(dotPath, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		next, exists := m[part]
		if !exists {
			return nil, false
		}
		cur = next
	}
	return cur, true
}

func stringifyJSONValue(v any) string {
	switch tv := v.(type) {
	case nil:
		return ""
	case string:
		return tv
	case float64:
		if tv == float64(int64(tv)) {
			return fmt.Sprintf("%d", int64(tv))
		}
		return fmt.Sprintf("%v", tv)
	case bool:
		return fmt.Sprintf("%t", tv)
	default:
		b, _ := json.Marshal(tv)
		return string(b)
	}
}

func normalizeJSON(raw []byte) string {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return string(raw)
	}
	out, err := json.Marshal(v)
	if err != nil {
		return string(raw)
	}
	return string(out)
}

// reconcileBodyWithRemote checks whether any top-level keys managed in desiredBody
// have drifted in remoteResp. If no drift occurred, returns changed=false so Terraform
// preserves exact formatting without spurious diffs.
func reconcileBodyWithRemote(desiredBody string, remoteResp []byte) (string, bool) {
	var desired map[string]any
	var remote map[string]any
	if json.Unmarshal([]byte(desiredBody), &desired) != nil || json.Unmarshal(remoteResp, &remote) != nil {
		return desiredBody, false
	}
	drifted := false
	projected := make(map[string]any, len(desired))
	for k, dv := range desired {
		if rv, ok := remote[k]; ok {
			if !reflect.DeepEqual(dv, rv) {
				drifted = true
			}
			projected[k] = rv
		} else {
			projected[k] = dv
		}
	}
	if !drifted {
		return desiredBody, false
	}
	b, err := json.Marshal(projected)
	if err != nil {
		return desiredBody, false
	}
	return string(b), true
}
