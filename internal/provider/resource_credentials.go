package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	verkada "github.com/taromurata/terraform-provider-verkada/internal/client"
)

// ==================== verkada_access_card ====================

type accessCardResource struct{ client *verkada.Client }

type accessCardModel struct {
	ID            types.String `tfsdk:"id"`
	UserID        types.String `tfsdk:"user_id"`
	ExternalID    types.String `tfsdk:"external_id"`
	Type          types.String `tfsdk:"type"`
	CardNumber    types.String `tfsdk:"card_number"`
	FacilityCode  types.String `tfsdk:"facility_code"`
	CardNumberHex types.String `tfsdk:"card_number_hex"`
	Active        types.Bool   `tfsdk:"active"`
}

func NewAccessCardResource() resource.Resource { return &accessCardResource{} }

func (r *accessCardResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_card"
}

func (r *accessCardResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an access card credential assigned to a Verkada Access User (/v2/access/credentials/cards).",
		Attributes: map[string]schema.Attribute{
			"id":              schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"user_id":         schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"external_id":     schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"type":            schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"card_number":     schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"facility_code":   schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"card_number_hex": schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"active":          schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		},
	}
}

func (r *accessCardResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *accessCardResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessCardModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.AddAccessCard(ctx, verkada.AccessCard{
		UserID:        plan.UserID.ValueString(),
		ExternalID:    plan.ExternalID.ValueString(),
		Type:          plan.Type.ValueString(),
		CardNumber:    plan.CardNumber.ValueString(),
		FacilityCode:  plan.FacilityCode.ValueString(),
		CardNumberHex: plan.CardNumberHex.ValueString(),
		Active:        plan.Active.ValueBool(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error adding access card", err.Error())
		return
	}
	plan.ID = types.StringValue(created.CardID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessCardResource) Read(_ context.Context, _ resource.ReadRequest, _ *resource.ReadResponse) {
	// Verkada v2 API does not expose a GET endpoint for individual cards; preserve state.
}

func (r *accessCardResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state accessCardModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_ = r.client.DeleteAccessCard(ctx, state.ID.ValueString(), state.UserID.ValueString(), state.ExternalID.ValueString())
	created, err := r.client.AddAccessCard(ctx, verkada.AccessCard{
		UserID:        plan.UserID.ValueString(),
		ExternalID:    plan.ExternalID.ValueString(),
		Type:          plan.Type.ValueString(),
		CardNumber:    plan.CardNumber.ValueString(),
		FacilityCode:  plan.FacilityCode.ValueString(),
		CardNumberHex: plan.CardNumberHex.ValueString(),
		Active:        plan.Active.ValueBool(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error recreating access card", err.Error())
		return
	}
	plan.ID = types.StringValue(created.CardID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessCardResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accessCardModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteAccessCard(ctx, state.ID.ValueString(), state.UserID.ValueString(), state.ExternalID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting access card", err.Error())
	}
}

// ==================== verkada_access_license_plate ====================

type accessLicensePlateResource struct{ client *verkada.Client }

type accessLicensePlateModel struct {
	ID                 types.String `tfsdk:"id"`
	UserID             types.String `tfsdk:"user_id"`
	ExternalID         types.String `tfsdk:"external_id"`
	LicensePlateNumber types.String `tfsdk:"license_plate_number"`
	Name               types.String `tfsdk:"name"`
	Active             types.Bool   `tfsdk:"active"`
}

func NewAccessLicensePlateResource() resource.Resource { return &accessLicensePlateResource{} }

func (r *accessLicensePlateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_license_plate"
}

func (r *accessLicensePlateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a license plate credential for a Verkada Access User (/v2/access/credentials/license_plates).",
		Attributes: map[string]schema.Attribute{
			"id":                   schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"user_id":              schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"external_id":          schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"license_plate_number": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"name":                 schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"active":               schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		},
	}
}

func (r *accessLicensePlateResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *accessLicensePlateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessLicensePlateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.AddAccessLicensePlate(ctx, verkada.AccessLicensePlate{
		UserID:             plan.UserID.ValueString(),
		ExternalID:         plan.ExternalID.ValueString(),
		LicensePlateNumber: plan.LicensePlateNumber.ValueString(),
		Name:               plan.Name.ValueString(),
		Active:             plan.Active.ValueBool(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error adding license plate credential", err.Error())
		return
	}
	plan.ID = types.StringValue(created.LicensePlateNumber)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessLicensePlateResource) Read(_ context.Context, _ resource.ReadRequest, _ *resource.ReadResponse) {
}

func (r *accessLicensePlateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state accessLicensePlateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.client.UpdateAccessLicensePlate(ctx, state.LicensePlateNumber.ValueString(), plan.UserID.ValueString(), plan.ExternalID.ValueString(), plan.Active.ValueBool()); err != nil {
		resp.Diagnostics.AddError("Error updating license plate credential", err.Error())
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessLicensePlateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accessLicensePlateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteAccessLicensePlate(ctx, state.LicensePlateNumber.ValueString(), state.UserID.ValueString(), state.ExternalID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting license plate credential", err.Error())
	}
}

// ==================== verkada_access_mfa_code ====================

type accessMFACodeResource struct{ client *verkada.Client }

type accessMFACodeModel struct {
	ID         types.String `tfsdk:"id"`
	UserID     types.String `tfsdk:"user_id"`
	ExternalID types.String `tfsdk:"external_id"`
	Code       types.String `tfsdk:"code"`
}

func NewAccessMFACodeResource() resource.Resource { return &accessMFACodeResource{} }

func (r *accessMFACodeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_mfa_code"
}

func (r *accessMFACodeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a 4-16 digit MFA code credential for a Verkada Access User (/v2/access/credentials/mfa_codes).",
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"user_id":     schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"external_id": schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"code":        schema.StringAttribute{Required: true, Sensitive: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *accessMFACodeResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *accessMFACodeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessMFACodeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.AddAccessMFACode(ctx, verkada.AccessMFACode{
		UserID:     plan.UserID.ValueString(),
		ExternalID: plan.ExternalID.ValueString(),
		Code:       plan.Code.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error adding MFA code", err.Error())
		return
	}
	plan.ID = types.StringValue(created.Code)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessMFACodeResource) Read(_ context.Context, _ resource.ReadRequest, _ *resource.ReadResponse) {
}

func (r *accessMFACodeResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
}

func (r *accessMFACodeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accessMFACodeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteAccessMFACode(ctx, state.Code.ValueString(), state.UserID.ValueString(), state.ExternalID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting MFA code", err.Error())
	}
}

// ==================== verkada_access_qr_code ====================

type accessQRCodeResource struct{ client *verkada.Client }

type accessQRCodeModel struct {
	ID              types.String `tfsdk:"id"`
	UserID          types.String `tfsdk:"user_id"`
	EncodingType    types.String `tfsdk:"encoding_type"`
	QRCode          types.String `tfsdk:"qr_code"`
	CardNumber      types.String `tfsdk:"card_number"`
	CardNumberHex   types.String `tfsdk:"card_number_hex"`
	FacilityCode    types.String `tfsdk:"facility_code"`
	Active          types.Bool   `tfsdk:"active"`
	ActivationState types.String `tfsdk:"activation_state"`
}

func NewAccessQRCodeResource() resource.Resource { return &accessQRCodeResource{} }

func (r *accessQRCodeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_qr_code"
}

func (r *accessQRCodeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a QR code credential for a Verkada Access User (/v2/access/users/{user_id}/credentials/qr_codes).",
		Attributes: map[string]schema.Attribute{
			"id":               schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"user_id":          schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"encoding_type":    schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("NONE"), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"qr_code":          schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"card_number":      schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"card_number_hex":  schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"facility_code":    schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"active":           schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
			"activation_state": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("active")},
		},
	}
}

func (r *accessQRCodeResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *accessQRCodeResource) toAPI(m accessQRCodeModel) verkada.AccessQRCode {
	return verkada.AccessQRCode{
		EncodingType:    m.EncodingType.ValueString(),
		QRCode:          m.QRCode.ValueString(),
		CardNumber:      m.CardNumber.ValueString(),
		CardNumberHex:   m.CardNumberHex.ValueString(),
		FacilityCode:    m.FacilityCode.ValueString(),
		Active:          m.Active.ValueBool(),
		ActivationState: m.ActivationState.ValueString(),
	}
}

func (r *accessQRCodeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessQRCodeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.client.AddAccessQRCode(ctx, plan.UserID.ValueString(), r.toAPI(plan)); err != nil {
		resp.Diagnostics.AddError("Error adding QR code credential", err.Error())
		return
	}
	plan.ID = types.StringValue(plan.UserID.ValueString() + ":" + firstNonEmpty(plan.QRCode.ValueString(), plan.CardNumber.ValueString(), plan.CardNumberHex.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessQRCodeResource) Read(_ context.Context, _ resource.ReadRequest, _ *resource.ReadResponse) {
}

func (r *accessQRCodeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state accessQRCodeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.client.UpdateAccessQRCode(ctx, plan.UserID.ValueString(), r.toAPI(plan)); err != nil {
		resp.Diagnostics.AddError("Error updating QR code credential", err.Error())
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessQRCodeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accessQRCodeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteAccessQRCode(ctx, state.UserID.ValueString(), r.toAPI(state)); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting QR code credential", err.Error())
	}
}
