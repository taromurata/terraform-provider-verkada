package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	verkada "github.com/taromurata/terraform-provider-verkada/internal/client"
)

// ==================== verkada_access_schedule_event ====================

type accessScheduleEventResource struct{ client *verkada.Client }

type accessScheduleEventResModel struct {
	ID            types.String `tfsdk:"id"`
	AccessLevelID types.String `tfsdk:"access_level_id"`
	StartTime     types.String `tfsdk:"start_time"`
	EndTime       types.String `tfsdk:"end_time"`
	DoorStatus    types.String `tfsdk:"door_status"`
	Frequency     types.String `tfsdk:"frequency"`
	Interval      types.Int64  `tfsdk:"interval"`
	ByDay         types.List   `tfsdk:"by_day"`
}

func NewAccessScheduleEventResource() resource.Resource { return &accessScheduleEventResource{} }

func (r *accessScheduleEventResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_schedule_event"
}

func (r *accessScheduleEventResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a standalone weekly schedule event on an existing Verkada Access Level.",
		Attributes: map[string]schema.Attribute{
			"id":              schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"access_level_id": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"start_time":      schema.StringAttribute{Required: true},
			"end_time":        schema.StringAttribute{Required: true},
			"door_status":     schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("access_granted")},
			"frequency":       schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("weekly")},
			"interval":        schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(1)},
			"by_day":          schema.ListAttribute{ElementType: types.StringType, Required: true},
		},
	}
}

func (r *accessScheduleEventResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *accessScheduleEventResource) toAPI(ctx context.Context, m accessScheduleEventResModel) verkada.AccessScheduleEvent {
	var days []string
	_ = m.ByDay.ElementsAs(ctx, &days, false)
	return verkada.AccessScheduleEvent{
		StartTime:  m.StartTime.ValueString(),
		EndTime:    m.EndTime.ValueString(),
		DoorStatus: m.DoorStatus.ValueString(),
		RecurrenceRule: verkada.AccessScheduleRecurrenceRule{
			Frequency: m.Frequency.ValueString(),
			Interval:  int(m.Interval.ValueInt64()),
			ByDay:     days,
		},
	}
}

func (r *accessScheduleEventResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessScheduleEventResModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreateAccessScheduleEvent(ctx, plan.AccessLevelID.ValueString(), r.toAPI(ctx, plan))
	if err != nil {
		resp.Diagnostics.AddError("Error creating access schedule event", err.Error())
		return
	}
	plan.ID = types.StringValue(created.AccessScheduleEventID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessScheduleEventResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state accessScheduleEventResModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ev, err := r.client.GetAccessScheduleEvent(ctx, state.AccessLevelID.ValueString(), state.ID.ValueString())
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading access schedule event", err.Error())
		return
	}
	state.StartTime = types.StringValue(ev.StartTime)
	state.EndTime = types.StringValue(ev.EndTime)
	if ev.DoorStatus != "" {
		state.DoorStatus = types.StringValue(ev.DoorStatus)
	}
	state.Frequency = types.StringValue(ev.RecurrenceRule.Frequency)
	state.Interval = types.Int64Value(int64(ev.RecurrenceRule.Interval))
	bd, diags := types.ListValueFrom(ctx, types.StringType, ev.RecurrenceRule.ByDay)
	resp.Diagnostics.Append(diags...)
	state.ByDay = bd
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *accessScheduleEventResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state accessScheduleEventResModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.client.UpdateAccessScheduleEvent(ctx, state.AccessLevelID.ValueString(), state.ID.ValueString(), r.toAPI(ctx, plan)); err != nil {
		resp.Diagnostics.AddError("Error updating access schedule event", err.Error())
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessScheduleEventResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accessScheduleEventResModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteAccessScheduleEvent(ctx, state.AccessLevelID.ValueString(), state.ID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting access schedule event", err.Error())
	}
}

// ==================== verkada_exception_calendar_exception ====================

type calendarExceptionResource struct{ client *verkada.Client }

type calendarExceptionResModel struct {
	ID            types.String `tfsdk:"id"`
	CalendarID    types.String `tfsdk:"calendar_id"`
	Date          types.String `tfsdk:"date"`
	DoorStatus    types.String `tfsdk:"door_status"`
	AllDayDefault types.Bool   `tfsdk:"all_day_default"`
	StartTime     types.String `tfsdk:"start_time"`
	EndTime       types.String `tfsdk:"end_time"`
	DoubleBadge   types.Bool   `tfsdk:"double_badge"`
	FirstPersonIn types.Bool   `tfsdk:"first_person_in"`
}

func NewCalendarExceptionResource() resource.Resource { return &calendarExceptionResource{} }

func (r *calendarExceptionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_exception_calendar_exception"
}

func (r *calendarExceptionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an individual Door Exception inside an existing Verkada Door Exception Calendar.",
		Attributes: map[string]schema.Attribute{
			"id":              schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"calendar_id":     schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"date":            schema.StringAttribute{Required: true},
			"door_status":     schema.StringAttribute{Required: true},
			"all_day_default": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"start_time":      schema.StringAttribute{Optional: true},
			"end_time":        schema.StringAttribute{Optional: true},
			"double_badge":    schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"first_person_in": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		},
	}
}

func (r *calendarExceptionResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *calendarExceptionResource) toAPI(m calendarExceptionResModel) verkada.DoorException {
	return verkada.DoorException{
		Date:          m.Date.ValueString(),
		DoorStatus:    m.DoorStatus.ValueString(),
		AllDayDefault: m.AllDayDefault.ValueBool(),
		StartTime:     m.StartTime.ValueString(),
		EndTime:       m.EndTime.ValueString(),
		DoubleBadge:   m.DoubleBadge.ValueBool(),
		FirstPersonIn: m.FirstPersonIn.ValueBool(),
	}
}

func (r *calendarExceptionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan calendarExceptionResModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreateCalendarException(ctx, plan.CalendarID.ValueString(), r.toAPI(plan))
	if err != nil {
		resp.Diagnostics.AddError("Error creating calendar exception", err.Error())
		return
	}
	plan.ID = types.StringValue(created.ExceptionID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *calendarExceptionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state calendarExceptionResModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ex, err := r.client.GetCalendarException(ctx, state.CalendarID.ValueString(), state.ID.ValueString())
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading calendar exception", err.Error())
		return
	}
	state.Date = types.StringValue(ex.Date)
	state.DoorStatus = types.StringValue(ex.DoorStatus)
	state.AllDayDefault = types.BoolValue(ex.AllDayDefault)
	state.StartTime = optString(ex.StartTime, state.StartTime)
	state.EndTime = optString(ex.EndTime, state.EndTime)
	state.DoubleBadge = types.BoolValue(ex.DoubleBadge)
	state.FirstPersonIn = types.BoolValue(ex.FirstPersonIn)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *calendarExceptionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state calendarExceptionResModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.client.UpdateCalendarException(ctx, state.CalendarID.ValueString(), state.ID.ValueString(), r.toAPI(plan)); err != nil {
		resp.Diagnostics.AddError("Error updating calendar exception", err.Error())
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *calendarExceptionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state calendarExceptionResModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteCalendarException(ctx, state.CalendarID.ValueString(), state.ID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting calendar exception", err.Error())
	}
}

// ==================== verkada_access_scenario_state ====================

type accessScenarioStateResource struct{ client *verkada.Client }

type accessScenarioStateModel struct {
	ID         types.String `tfsdk:"id"`
	ScenarioID types.String `tfsdk:"scenario_id"`
	Active     types.Bool   `tfsdk:"active"`
}

func NewAccessScenarioStateResource() resource.Resource { return &accessScenarioStateResource{} }

func (r *accessScenarioStateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_scenario_state"
}

func (r *accessScenarioStateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Declaratively manages the activation state (active/released) of a Verkada Access Scenario (lockdown).",
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"scenario_id": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"active":      schema.BoolAttribute{Required: true},
		},
	}
}

func (r *accessScenarioStateResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *accessScenarioStateResource) apply(ctx context.Context, m *accessScenarioStateModel) error {
	sid := m.ScenarioID.ValueString()
	var err error
	if m.Active.ValueBool() {
		err = r.client.ActivateAccessScenario(ctx, sid)
	} else {
		err = r.client.ReleaseAccessScenario(ctx, sid)
	}
	if err != nil {
		return err
	}
	m.ID = types.StringValue(sid)
	return nil
}

func (r *accessScenarioStateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessScenarioStateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.apply(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error setting scenario state", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessScenarioStateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state accessScenarioStateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	list, err := r.client.ListAccessScenarios(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error reading access scenarios", err.Error())
		return
	}
	for _, sc := range list {
		if sc.ScenarioID == state.ScenarioID.ValueString() {
			state.Active = types.BoolValue(sc.State == "active" || sc.State == "activated")
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *accessScenarioStateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan accessScenarioStateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.apply(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error updating scenario state", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessScenarioStateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accessScenarioStateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if !resp.Diagnostics.HasError() {
		_ = r.client.ReleaseAccessScenario(ctx, state.ScenarioID.ValueString())
	}
}

// ==================== verkada_person_of_interest ====================

type personOfInterestResource struct{ client *verkada.Client }

type personOfInterestModel struct {
	ID          types.String `tfsdk:"id"`
	Label       types.String `tfsdk:"label"`
	Base64Image types.String `tfsdk:"base64_image"`
}

func NewPersonOfInterestResource() resource.Resource { return &personOfInterestResource{} }

func (r *personOfInterestResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_person_of_interest"
}

func (r *personOfInterestResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Person of Interest in Verkada Command (/v2/cameras/people/persons_of_interest).",
		Attributes: map[string]schema.Attribute{
			"id":           schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"label":        schema.StringAttribute{Required: true},
			"base64_image": schema.StringAttribute{Required: true, Sensitive: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *personOfInterestResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *personOfInterestResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan personOfInterestModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreatePersonOfInterest(ctx, plan.Label.ValueString(), plan.Base64Image.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error creating Person of Interest", err.Error())
		return
	}
	plan.ID = types.StringValue(created.PersonID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *personOfInterestResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state personOfInterestModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	list, err := r.client.ListPersonsOfInterest(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Persons of Interest", err.Error())
		return
	}
	for _, p := range list {
		if p.PersonID == state.ID.ValueString() {
			state.Label = types.StringValue(p.Label)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *personOfInterestResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state personOfInterestModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.client.UpdatePersonOfInterest(ctx, state.ID.ValueString(), plan.Label.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error updating Person of Interest", err.Error())
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *personOfInterestResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state personOfInterestModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeletePersonOfInterest(ctx, state.ID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting Person of Interest", err.Error())
	}
}

// ==================== verkada_helix_event ====================

type helixEventResource struct{ client *verkada.Client }

type helixEventModel struct {
	ID             types.String `tfsdk:"id"`
	EventTypeUID   types.String `tfsdk:"event_type_uid"`
	CameraID       types.String `tfsdk:"camera_id"`
	OccurredAt     types.String `tfsdk:"occurred_at"`
	Flagged        types.Bool   `tfsdk:"flagged"`
	AttributesJSON types.String `tfsdk:"attributes_json"`
}

func NewHelixEventResource() resource.Resource { return &helixEventResource{} }

func (r *helixEventResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_helix_event"
}

func (r *helixEventResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Verkada Helix video-tagging event (/v2/cameras/helix/events).",
		Attributes: map[string]schema.Attribute{
			"id":              schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"event_type_uid":  schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"camera_id":       schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"occurred_at":     schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"flagged":         schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"attributes_json": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("{}")},
		},
	}
}

func (r *helixEventResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *helixEventResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan helixEventModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	attrs := map[string]any{}
	if err := json.Unmarshal([]byte(plan.AttributesJSON.ValueString()), &attrs); err != nil {
		resp.Diagnostics.AddError("Invalid attributes_json", err.Error())
		return
	}
	created, err := r.client.CreateHelixEvent(ctx, verkada.HelixEvent{
		EventTypeUID: plan.EventTypeUID.ValueString(),
		CameraID:     plan.CameraID.ValueString(),
		OccurredAt:   plan.OccurredAt.ValueString(),
		Flagged:      plan.Flagged.ValueBool(),
		Attributes:   attrs,
	})
	if err != nil {
		resp.Diagnostics.AddError("Error creating Helix event", err.Error())
		return
	}
	plan.ID = types.StringValue(created.EventID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *helixEventResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state helixEventModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ev, err := r.client.GetHelixEvent(ctx, state.ID.ValueString())
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Helix event", err.Error())
		return
	}
	state.Flagged = types.BoolValue(ev.Flagged)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *helixEventResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state helixEventModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	attrs := map[string]any{}
	_ = json.Unmarshal([]byte(plan.AttributesJSON.ValueString()), &attrs)
	if _, err := r.client.UpdateHelixEvent(ctx, state.ID.ValueString(), plan.Flagged.ValueBool(), attrs); err != nil {
		resp.Diagnostics.AddError("Error updating Helix event", err.Error())
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *helixEventResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state helixEventModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteHelixEvent(ctx, state.ID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting Helix event", err.Error())
	}
}

// ==================== verkada_guest_approved_list_member ====================

type guestApprovedMemberResource struct{ client *verkada.Client }

type guestApprovedMemberModel struct {
	ID                  types.String `tfsdk:"id"`
	ApprovedListIDs     types.Set    `tfsdk:"approved_list_ids"`
	FullName            types.String `tfsdk:"full_name"`
	Email               types.String `tfsdk:"email"`
	ExternalID          types.String `tfsdk:"external_id"`
	PhoneNumber         types.String `tfsdk:"phone_number"`
	Address             types.String `tfsdk:"address"`
	DateOfBirth         types.String `tfsdk:"date_of_birth"`
	ExpirationTimestamp types.String `tfsdk:"expiration_timestamp"`
}

func NewGuestApprovedListMemberResource() resource.Resource { return &guestApprovedMemberResource{} }

func (r *guestApprovedMemberResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_guest_approved_list_member"
}

func (r *guestApprovedMemberResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a person's membership across one or more Verkada Guest Approved Lists.",
		Attributes: map[string]schema.Attribute{
			"id":                   schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"approved_list_ids":    schema.SetAttribute{ElementType: types.StringType, Required: true},
			"full_name":            schema.StringAttribute{Required: true},
			"email":                schema.StringAttribute{Required: true},
			"external_id":          schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"phone_number":         schema.StringAttribute{Optional: true},
			"address":              schema.StringAttribute{Optional: true},
			"date_of_birth":        schema.StringAttribute{Optional: true},
			"expiration_timestamp": schema.StringAttribute{Optional: true},
		},
	}
}

func (r *guestApprovedMemberResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *guestApprovedMemberResource) upsert(ctx context.Context, m *guestApprovedMemberModel) error {
	var listIDs []string
	_ = m.ApprovedListIDs.ElementsAs(ctx, &listIDs, false)
	err := r.client.AddPeopleToApprovedLists(ctx, []verkada.GuestApprovedPersonRequest{{
		ApprovedListIDs:     listIDs,
		FullName:            m.FullName.ValueString(),
		Email:               m.Email.ValueString(),
		ExternalID:          m.ExternalID.ValueString(),
		PhoneNumber:         m.PhoneNumber.ValueString(),
		Address:             m.Address.ValueString(),
		DateOfBirth:         m.DateOfBirth.ValueString(),
		ExpirationTimestamp: m.ExpirationTimestamp.ValueString(),
	}})
	if err != nil {
		return err
	}
	m.ID = m.ExternalID
	return nil
}

func (r *guestApprovedMemberResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan guestApprovedMemberModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.upsert(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error adding approved list member", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *guestApprovedMemberResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state guestApprovedMemberModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var listIDs []string
	_ = state.ApprovedListIDs.ElementsAs(ctx, &listIDs, false)
	if len(listIDs) > 0 {
		members, err := r.client.ListGuestApprovedListMembers(ctx, listIDs[0])
		if err == nil {
			found := false
			for _, m := range members {
				if m.ExternalID == state.ExternalID.ValueString() || m.Email == state.Email.ValueString() {
					found = true
					break
				}
			}
			if !found {
				resp.State.RemoveResource(ctx)
				return
			}
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *guestApprovedMemberResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan guestApprovedMemberModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.upsert(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error updating approved list member", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *guestApprovedMemberResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state guestApprovedMemberModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var listIDs []string
	_ = state.ApprovedListIDs.ElementsAs(ctx, &listIDs, false)
	if err := r.client.RemovePeopleFromApprovedLists(ctx, "", state.ExternalID.ValueString(), listIDs); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error removing approved list member", err.Error())
	}
}

// ==================== verkada_guest_event ====================

type guestEventResource struct{ client *verkada.Client }

type guestEventTimeModel struct {
	StartTime types.String `tfsdk:"start_time"`
	EndTime   types.String `tfsdk:"end_time"`
}

type guestEventModel struct {
	ID               types.String          `tfsdk:"id"`
	SiteID           types.String          `tfsdk:"site_id"`
	HostID           types.String          `tfsdk:"host_id"`
	GuestTypeID      types.String          `tfsdk:"guest_type_id"`
	EventName        types.String          `tfsdk:"event_name"`
	EventDescription types.String          `tfsdk:"event_description"`
	EventAddress     types.String          `tfsdk:"event_address"`
	RSVPEnabled      types.Bool            `tfsdk:"rsvp_enabled"`
	WalkInEnabled    types.Bool            `tfsdk:"walk_in_enabled"`
	EventTimes       []guestEventTimeModel `tfsdk:"event_times"`
	RSVPLink         types.String          `tfsdk:"rsvp_link"`
}

func NewGuestEventResource() resource.Resource { return &guestEventResource{} }

func (r *guestEventResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_guest_event"
}

func (r *guestEventResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Verkada Guest pre-registered visitor event (/v2/guest/guest_events).",
		Attributes: map[string]schema.Attribute{
			"id":                schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"site_id":           schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"host_id":           schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"guest_type_id":     schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"event_name":        schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"event_description": schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"event_address":     schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"rsvp_enabled":      schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"walk_in_enabled":   schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"event_times": schema.ListNestedAttribute{
				Required: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"start_time": schema.StringAttribute{Required: true},
						"end_time":   schema.StringAttribute{Required: true},
					},
				},
			},
			"rsvp_link": schema.StringAttribute{Computed: true},
		},
	}
}

func (r *guestEventResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *guestEventResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan guestEventModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	times := make([]verkada.GuestEventTime, 0, len(plan.EventTimes))
	for _, t := range plan.EventTimes {
		times = append(times, verkada.GuestEventTime{StartTime: t.StartTime.ValueString(), EndTime: t.EndTime.ValueString()})
	}
	created, err := r.client.CreateGuestEvent(ctx, verkada.GuestEventCreateRequest{
		SiteID:           plan.SiteID.ValueString(),
		HostID:           plan.HostID.ValueString(),
		GuestTypeID:      plan.GuestTypeID.ValueString(),
		EventName:        plan.EventName.ValueString(),
		EventDescription: plan.EventDescription.ValueString(),
		EventAddress:     plan.EventAddress.ValueString(),
		RSVPEnabled:      plan.RSVPEnabled.ValueBool(),
		WalkInEnabled:    plan.WalkInEnabled.ValueBool(),
		EventTimes:       times,
	})
	if err != nil {
		resp.Diagnostics.AddError("Error creating Guest event", err.Error())
		return
	}
	plan.ID = types.StringValue(created.GuestEventID)
	plan.RSVPLink = types.StringValue(created.RSVPLink)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *guestEventResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state guestEventModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ev, err := r.client.GetGuestEvent(ctx, state.ID.ValueString())
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Guest event", err.Error())
		return
	}
	state.RSVPLink = types.StringValue(ev.RSVPLink)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *guestEventResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
}

func (r *guestEventResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state guestEventModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteGuestEvent(ctx, state.ID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting Guest event", err.Error())
	}
}
