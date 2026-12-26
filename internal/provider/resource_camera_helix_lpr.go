package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	verkada "github.com/taromurata/terraform-provider-verkada/internal/client"
)

// ==================== verkada_helix_event_type ====================

type helixEventTypeResource struct{ client *verkada.Client }

type helixEventTypeModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	EventSchema types.Map    `tfsdk:"event_schema"`
}

func NewHelixEventTypeResource() resource.Resource { return &helixEventTypeResource{} }

func (r *helixEventTypeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_helix_event_type"
}

func (r *helixEventTypeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Verkada Helix custom event type schema.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name":         schema.StringAttribute{Required: true},
			"event_schema": schema.MapAttribute{ElementType: types.StringType, Required: true},
		},
	}
}

func (r *helixEventTypeResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *helixEventTypeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan helixEventTypeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	sc := map[string]string{}
	resp.Diagnostics.Append(plan.EventSchema.ElementsAs(ctx, &sc, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreateHelixEventType(ctx, plan.Name.ValueString(), sc)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Helix event type", err.Error())
		return
	}
	plan.ID = types.StringValue(created.EventTypeUID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *helixEventTypeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state helixEventTypeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	h, err := r.client.GetHelixEventType(ctx, state.ID.ValueString())
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Helix event type", err.Error())
		return
	}
	state.ID = types.StringValue(h.EventTypeUID)
	state.Name = types.StringValue(h.Name)
	mv, diags := types.MapValueFrom(ctx, types.StringType, h.EventSchema)
	resp.Diagnostics.Append(diags...)
	state.EventSchema = mv
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *helixEventTypeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state helixEventTypeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	sc := map[string]string{}
	resp.Diagnostics.Append(plan.EventSchema.ElementsAs(ctx, &sc, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.client.UpdateHelixEventType(ctx, state.ID.ValueString(), plan.Name.ValueString(), sc); err != nil {
		resp.Diagnostics.AddError("Error updating Helix event type", err.Error())
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *helixEventTypeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state helixEventTypeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteHelixEventType(ctx, state.ID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting Helix event type", err.Error())
	}
}

func (r *helixEventTypeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// ==================== verkada_lpr_license_plate_of_interest ====================

type lprPlateResource struct{ client *verkada.Client }

type lprPlateModel struct {
	ID           types.String `tfsdk:"id"`
	LicensePlate types.String `tfsdk:"license_plate"`
	Description  types.String `tfsdk:"description"`
}

func NewLPRPlateResource() resource.Resource { return &lprPlateResource{} }

func (r *lprPlateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_lpr_license_plate_of_interest"
}

func (r *lprPlateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a License Plate of Interest in Verkada Command.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"license_plate": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"description": schema.StringAttribute{Required: true},
		},
	}
}

func (r *lprPlateResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *lprPlateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan lprPlateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreateLicensePlateOfInterest(ctx, plan.LicensePlate.ValueString(), plan.Description.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error creating LPR plate of interest", err.Error())
		return
	}
	plan.ID = types.StringValue(created.LicensePlate)
	plan.LicensePlate = types.StringValue(created.LicensePlate)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *lprPlateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state lprPlateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	plates, err := r.client.ListLicensePlatesOfInterest(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error reading LPR plates", err.Error())
		return
	}
	target := state.LicensePlate.ValueString()
	if target == "" {
		target = state.ID.ValueString()
	}
	for _, p := range plates {
		if p.LicensePlate == target {
			state.ID = types.StringValue(p.LicensePlate)
			state.LicensePlate = types.StringValue(p.LicensePlate)
			state.Description = types.StringValue(p.Description)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *lprPlateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state lprPlateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.client.UpdateLicensePlateOfInterest(ctx, state.LicensePlate.ValueString(), plan.Description.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error updating LPR plate", err.Error())
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *lprPlateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state lprPlateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteLicensePlateOfInterest(ctx, state.LicensePlate.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting LPR plate", err.Error())
	}
}

func (r *lprPlateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("license_plate"), req.ID)...)
}

// ==================== verkada_camera_cloud_backup ====================

type cameraCloudBackupResource struct{ client *verkada.Client }

type cameraCloudBackupModel struct {
	ID            types.String `tfsdk:"id"`
	CameraID      types.String `tfsdk:"camera_id"`
	Enabled       types.Bool   `tfsdk:"enabled"`
	BackupDays    types.Set    `tfsdk:"backup_days"`
	BackupStart   types.String `tfsdk:"backup_start"`
	BackupEnd     types.String `tfsdk:"backup_end"`
	UploadStart   types.String `tfsdk:"upload_start"`
	UploadEnd     types.String `tfsdk:"upload_end"`
	VideoQuality  types.String `tfsdk:"video_quality"`
	VideoToUpload types.String `tfsdk:"video_to_upload"`
}

func NewCameraCloudBackupResource() resource.Resource { return &cameraCloudBackupResource{} }

func (r *cameraCloudBackupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_camera_cloud_backup"
}

func (r *cameraCloudBackupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages Cloud Backup settings for a Verkada camera.",
		Attributes: map[string]schema.Attribute{
			"id":              schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"camera_id":       schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"enabled":         schema.BoolAttribute{Required: true},
			"backup_days":     schema.SetAttribute{ElementType: types.StringType, Required: true},
			"backup_start":    schema.StringAttribute{Required: true},
			"backup_end":      schema.StringAttribute{Required: true},
			"upload_start":    schema.StringAttribute{Required: true},
			"upload_end":      schema.StringAttribute{Required: true},
			"video_quality":   schema.StringAttribute{Required: true},
			"video_to_upload": schema.StringAttribute{Required: true},
		},
	}
}

func (r *cameraCloudBackupResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *cameraCloudBackupResource) apply(ctx context.Context, m *cameraCloudBackupModel) error {
	var days []string
	_ = m.BackupDays.ElementsAs(ctx, &days, false)
	_, err := r.client.PutCloudBackupSettings(ctx, m.CameraID.ValueString(), verkada.CloudBackupSettings{
		Enabled:       m.Enabled.ValueBool(),
		BackupDays:    days,
		BackupWindow:  verkada.CloudBackupWindow{StartTime: m.BackupStart.ValueString(), EndTime: m.BackupEnd.ValueString()},
		UploadWindow:  verkada.CloudBackupWindow{StartTime: m.UploadStart.ValueString(), EndTime: m.UploadEnd.ValueString()},
		VideoQuality:  m.VideoQuality.ValueString(),
		VideoToUpload: m.VideoToUpload.ValueString(),
	})
	if err != nil {
		return err
	}
	m.ID = m.CameraID
	return nil
}

func (r *cameraCloudBackupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan cameraCloudBackupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.apply(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error configuring camera cloud backup", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *cameraCloudBackupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state cameraCloudBackupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	cb, err := r.client.GetCloudBackupSettings(ctx, state.CameraID.ValueString())
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading camera cloud backup", err.Error())
		return
	}
	state.ID = types.StringValue(cb.CameraID)
	state.CameraID = types.StringValue(cb.CameraID)
	state.Enabled = types.BoolValue(cb.Enabled)
	ds, diags := types.SetValueFrom(ctx, types.StringType, cb.BackupDays)
	resp.Diagnostics.Append(diags...)
	state.BackupDays = ds
	state.BackupStart = types.StringValue(cb.BackupWindow.StartTime)
	state.BackupEnd = types.StringValue(cb.BackupWindow.EndTime)
	state.UploadStart = types.StringValue(cb.UploadWindow.StartTime)
	state.UploadEnd = types.StringValue(cb.UploadWindow.EndTime)
	state.VideoQuality = types.StringValue(cb.VideoQuality)
	state.VideoToUpload = types.StringValue(cb.VideoToUpload)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *cameraCloudBackupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan cameraCloudBackupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.apply(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error updating camera cloud backup", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *cameraCloudBackupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state cameraCloudBackupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.Enabled = types.BoolValue(false)
	_ = r.apply(ctx, &state)
}

// ==================== verkada_camera_audio ====================

type cameraAudioResource struct{ client *verkada.Client }

type cameraAudioModel struct {
	ID       types.String `tfsdk:"id"`
	CameraID types.String `tfsdk:"camera_id"`
	Enabled  types.Bool   `tfsdk:"enabled"`
}

func NewCameraAudioResource() resource.Resource { return &cameraAudioResource{} }

func (r *cameraAudioResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_camera_audio"
}

func (r *cameraAudioResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages audio recording status for a Verkada camera (requires audio_api_key).",
		Attributes: map[string]schema.Attribute{
			"id":        schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"camera_id": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"enabled":   schema.BoolAttribute{Required: true},
		},
	}
}

func (r *cameraAudioResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *cameraAudioResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan cameraAudioModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.SetCameraAudio(ctx, plan.CameraID.ValueString(), plan.Enabled.ValueBool()); err != nil {
		resp.Diagnostics.AddError("Error setting camera audio", err.Error())
		return
	}
	plan.ID = plan.CameraID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *cameraAudioResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state cameraAudioModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	a, err := r.client.GetCameraAudio(ctx, state.CameraID.ValueString())
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading camera audio", err.Error())
		return
	}
	state.ID = types.StringValue(a.CameraID)
	state.CameraID = types.StringValue(a.CameraID)
	state.Enabled = types.BoolValue(a.Enabled)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *cameraAudioResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan cameraAudioModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.SetCameraAudio(ctx, plan.CameraID.ValueString(), plan.Enabled.ValueBool()); err != nil {
		resp.Diagnostics.AddError("Error updating camera audio", err.Error())
		return
	}
	plan.ID = plan.CameraID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *cameraAudioResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state cameraAudioModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if !resp.Diagnostics.HasError() {
		_ = r.client.SetCameraAudio(ctx, state.CameraID.ValueString(), false)
	}
}

// ==================== verkada_camera_mqtt_config ====================

type cameraMQTTConfigResource struct{ client *verkada.Client }

type cameraMQTTConfigModel struct {
	ID             types.String `tfsdk:"id"`
	CameraID       types.String `tfsdk:"camera_id"`
	BrokerHostPort types.String `tfsdk:"broker_host_port"`
	BrokerCert     types.String `tfsdk:"broker_cert"`
	ClientUsername types.String `tfsdk:"client_username"`
	ClientPassword types.String `tfsdk:"client_password"`
}

func NewCameraMQTTConfigResource() resource.Resource { return &cameraMQTTConfigResource{} }

func (r *cameraMQTTConfigResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_camera_mqtt_config"
}

func (r *cameraMQTTConfigResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages Object Position MQTT broker configuration for a Verkada camera.",
		Attributes: map[string]schema.Attribute{
			"id":               schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"camera_id":        schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"broker_host_port": schema.StringAttribute{Required: true},
			"broker_cert":      schema.StringAttribute{Required: true},
			"client_username":  schema.StringAttribute{Optional: true},
			"client_password":  schema.StringAttribute{Optional: true, Sensitive: true, Computed: true, Default: stringdefault.StaticString("")},
		},
	}
}

func (r *cameraMQTTConfigResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *cameraMQTTConfigResource) apply(ctx context.Context, m *cameraMQTTConfigModel) error {
	_, err := r.client.PutCameraMQTTConfig(ctx, m.CameraID.ValueString(), verkada.CameraMQTTConfig{
		BrokerHostPort: m.BrokerHostPort.ValueString(),
		BrokerCert:     m.BrokerCert.ValueString(),
		ClientUsername: m.ClientUsername.ValueString(),
		ClientPassword: m.ClientPassword.ValueString(),
	})
	if err != nil {
		return err
	}
	m.ID = m.CameraID
	return nil
}

func (r *cameraMQTTConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan cameraMQTTConfigModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.apply(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error configuring camera MQTT", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *cameraMQTTConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state cameraMQTTConfigModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	mq, err := r.client.GetCameraMQTTConfig(ctx, state.CameraID.ValueString())
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading camera MQTT config", err.Error())
		return
	}
	state.ID = types.StringValue(mq.CameraID)
	state.CameraID = types.StringValue(mq.CameraID)
	state.BrokerHostPort = types.StringValue(mq.BrokerHostPort)
	state.BrokerCert = types.StringValue(mq.BrokerCert)
	state.ClientUsername = optString(mq.ClientUsername, state.ClientUsername)
	// Preserve state.ClientPassword because Verkada API never returns passwords on GET
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *cameraMQTTConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan cameraMQTTConfigModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.apply(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error updating camera MQTT config", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *cameraMQTTConfigResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
	// Verkada API does not expose a DELETE for camera MQTT config; remove from Terraform state.
}

// ==================== verkada_guest_deny_list ====================

type guestDenyListResource struct{ client *verkada.Client }

type denyListEntryModel struct {
	FirstName   types.String `tfsdk:"first_name"`
	LastName    types.String `tfsdk:"last_name"`
	DateOfBirth types.String `tfsdk:"date_of_birth"`
	Description types.String `tfsdk:"description"`
}

type guestDenyListModel struct {
	ID      types.String         `tfsdk:"id"`
	SiteID  types.String         `tfsdk:"site_id"`
	Entries []denyListEntryModel `tfsdk:"entries"`
}

func NewGuestDenyListResource() resource.Resource { return &guestDenyListResource{} }

func (r *guestDenyListResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_guest_deny_list"
}

func (r *guestDenyListResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an organization-wide or site-scoped Verkada Guest Deny List.",
		Attributes: map[string]schema.Attribute{
			"id":      schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"site_id": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"entries": schema.ListNestedAttribute{
				Required: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"first_name":    schema.StringAttribute{Required: true},
						"last_name":     schema.StringAttribute{Required: true},
						"date_of_birth": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
						"description":   schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
					},
				},
			},
		},
	}
}

func (r *guestDenyListResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *guestDenyListResource) upload(ctx context.Context, m *guestDenyListModel) error {
	sid := m.SiteID.ValueString()
	entries := make([]verkada.GuestDenyListEntry, 0, len(m.Entries))
	for _, e := range m.Entries {
		entries = append(entries, verkada.GuestDenyListEntry{
			FirstName:   e.FirstName.ValueString(),
			LastName:    e.LastName.ValueString(),
			DateOfBirth: e.DateOfBirth.ValueString(),
			Description: e.Description.ValueString(),
		})
	}
	if err := r.client.UploadGuestDenyList(ctx, sid, entries); err != nil {
		return err
	}
	if sid == "" {
		m.ID = types.StringValue("org")
	} else {
		m.ID = types.StringValue(sid)
	}
	return nil
}

func (r *guestDenyListResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan guestDenyListModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.upload(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error uploading Guest deny list", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *guestDenyListResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state guestDenyListModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	dl, err := r.client.GetGuestDenyList(ctx, state.SiteID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading Guest deny list", err.Error())
		return
	}
	if len(dl.Entries) == 0 {
		resp.State.RemoveResource(ctx)
		return
	}
	entries := make([]denyListEntryModel, 0, len(dl.Entries))
	for _, e := range dl.Entries {
		entries = append(entries, denyListEntryModel{
			FirstName:   types.StringValue(e.FirstName),
			LastName:    types.StringValue(e.LastName),
			DateOfBirth: types.StringValue(e.DateOfBirth),
			Description: types.StringValue(e.Description),
		})
	}
	state.Entries = entries
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *guestDenyListResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan guestDenyListModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_ = r.client.DeleteGuestDenyList(ctx, plan.SiteID.ValueString())
	if err := r.upload(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error updating Guest deny list", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *guestDenyListResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state guestDenyListModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteGuestDenyList(ctx, state.SiteID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting Guest deny list", err.Error())
	}
}
