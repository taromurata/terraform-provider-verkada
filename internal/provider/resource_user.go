package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	verkada "github.com/taromurata/terraform-provider-verkada/internal/client"
)

// ==================== verkada_user ====================

var (
	_ resource.Resource                = &userResource{}
	_ resource.ResourceWithConfigure   = &userResource{}
	_ resource.ResourceWithImportState = &userResource{}
)

type userResource struct {
	client *verkada.Client
}

type userModel struct {
	ID            types.String `tfsdk:"id"`
	ExternalID    types.String `tfsdk:"external_id"`
	Email         types.String `tfsdk:"email"`
	FirstName     types.String `tfsdk:"first_name"`
	MiddleName    types.String `tfsdk:"middle_name"`
	LastName      types.String `tfsdk:"last_name"`
	Phone         types.String `tfsdk:"phone"`
	CompanyName   types.String `tfsdk:"company_name"`
	Department    types.String `tfsdk:"department"`
	DepartmentID  types.String `tfsdk:"department_id"`
	EmployeeID    types.String `tfsdk:"employee_id"`
	EmployeeTitle types.String `tfsdk:"employee_title"`
	EmployeeType  types.String `tfsdk:"employee_type"`
	Active        types.Bool   `tfsdk:"active"`
}

func NewUserResource() resource.Resource { return &userResource{} }

func (r *userResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (r *userResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Verkada Command Core User (/v2/core/users).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Verkada user_id.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"external_id":    schema.StringAttribute{Optional: true},
			"email":          schema.StringAttribute{Optional: true},
			"first_name":     schema.StringAttribute{Optional: true},
			"middle_name":    schema.StringAttribute{Optional: true},
			"last_name":      schema.StringAttribute{Optional: true},
			"phone":          schema.StringAttribute{Optional: true},
			"company_name":   schema.StringAttribute{Optional: true},
			"department":     schema.StringAttribute{Optional: true},
			"department_id":  schema.StringAttribute{Optional: true},
			"employee_id":    schema.StringAttribute{Optional: true},
			"employee_title": schema.StringAttribute{Optional: true},
			"employee_type":  schema.StringAttribute{Optional: true},
			"active":         schema.BoolAttribute{Computed: true},
		},
	}
}

func (r *userResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*verkada.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("expected *verkada.Client, got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *userResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan userModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreateCoreUser(ctx, modelToUserReq(plan))
	if err != nil {
		resp.Diagnostics.AddError("Error creating Verkada user", err.Error())
		return
	}
	applyUserToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *userResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state userModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	u, err := r.client.GetCoreUser(ctx, state.ID.ValueString(), "")
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Verkada user", err.Error())
		return
	}
	applyUserToModel(u, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *userResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state userModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	updated, err := r.client.UpdateCoreUser(ctx, state.ID.ValueString(), "", modelToUserReq(plan))
	if err != nil {
		resp.Diagnostics.AddError("Error updating Verkada user", err.Error())
		return
	}
	applyUserToModel(updated, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *userResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state userModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteCoreUser(ctx, state.ID.ValueString(), ""); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting Verkada user", err.Error())
	}
}

func (r *userResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func modelToUserReq(m userModel) verkada.CreateUserRequest {
	return verkada.CreateUserRequest{
		ExternalID:    m.ExternalID.ValueString(),
		Email:         m.Email.ValueString(),
		FirstName:     m.FirstName.ValueString(),
		MiddleName:    m.MiddleName.ValueString(),
		LastName:      m.LastName.ValueString(),
		Phone:         m.Phone.ValueString(),
		CompanyName:   m.CompanyName.ValueString(),
		Department:    m.Department.ValueString(),
		DepartmentID:  m.DepartmentID.ValueString(),
		EmployeeID:    m.EmployeeID.ValueString(),
		EmployeeTitle: m.EmployeeTitle.ValueString(),
		EmployeeType:  m.EmployeeType.ValueString(),
	}
}

func applyUserToModel(u *verkada.CoreUser, m *userModel) {
	m.ID = types.StringValue(u.UserID)
	m.ExternalID = optString(u.ExternalID, m.ExternalID)
	m.Email = optString(u.Email, m.Email)
	m.FirstName = optString(u.FirstName, m.FirstName)
	m.MiddleName = optString(u.MiddleName, m.MiddleName)
	m.LastName = optString(u.LastName, m.LastName)
	m.Phone = optString(u.Phone, m.Phone)
	m.CompanyName = optString(u.CompanyName, m.CompanyName)
	m.Department = optString(u.Department, m.Department)
	m.DepartmentID = optString(u.DepartmentID, m.DepartmentID)
	m.EmployeeID = optString(u.EmployeeID, m.EmployeeID)
	m.EmployeeTitle = optString(u.EmployeeTitle, m.EmployeeTitle)
	m.EmployeeType = optString(u.EmployeeType, m.EmployeeType)
	m.Active = types.BoolValue(u.Active)
}

func optString(v string, prev types.String) types.String {
	if v == "" && prev.IsNull() {
		return types.StringNull()
	}
	return types.StringValue(v)
}

// ==================== verkada_access_user ====================

var (
	_ resource.Resource                = &accessUserResource{}
	_ resource.ResourceWithConfigure   = &accessUserResource{}
	_ resource.ResourceWithImportState = &accessUserResource{}
)

type accessUserResource struct {
	client *verkada.Client
}

type accessUserModel struct {
	ID        types.String `tfsdk:"id"`
	UserID    types.String `tfsdk:"user_id"`
	BLEUnlock types.Bool   `tfsdk:"ble_unlock"`
	EntryCode types.String `tfsdk:"entry_code"`
	StartDate types.String `tfsdk:"start_date"`
	EndDate   types.String `tfsdk:"end_date"`
}

func NewAccessUserResource() resource.Resource { return &accessUserResource{} }

func (r *accessUserResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_user"
}

func (r *accessUserResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages Access Control settings (BLE unlock, keypad entry code, active date range) for a Verkada user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"user_id": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"ble_unlock": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
			},
			"entry_code": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
			},
			"start_date": schema.StringAttribute{Optional: true},
			"end_date":   schema.StringAttribute{Optional: true},
		},
	}
}

func (r *accessUserResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.client = req.ProviderData.(*verkada.Client)
}

func (r *accessUserResource) sync(ctx context.Context, plan *accessUserModel) error {
	uid := plan.UserID.ValueString()
	if err := r.client.SetAccessUserBLE(ctx, uid, plan.BLEUnlock.ValueBool()); err != nil {
		return err
	}
	if !plan.EntryCode.IsNull() && plan.EntryCode.ValueString() != "" {
		if err := r.client.SetAccessUserEntryCode(ctx, uid, plan.EntryCode.ValueString(), true); err != nil {
			return err
		}
	} else {
		if err := r.client.DeleteAccessUserEntryCode(ctx, uid); err != nil && !verkada.IsNotFound(err) {
			return err
		}
	}
	if !plan.StartDate.IsNull() || !plan.EndDate.IsNull() {
		if _, err := r.client.PatchAccessUserDateRange(ctx, uid, plan.StartDate.ValueString(), plan.EndDate.ValueString()); err != nil {
			return err
		}
	}
	plan.ID = types.StringValue(uid)
	return nil
}

func (r *accessUserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessUserModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.sync(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error configuring Verkada access user", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessUserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state accessUserModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	uid := state.UserID.ValueString()
	if uid == "" {
		uid = state.ID.ValueString()
	}
	au, err := r.client.GetAccessUser(ctx, uid)
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Verkada access user", err.Error())
		return
	}
	state.ID = types.StringValue(uid)
	state.UserID = types.StringValue(uid)
	state.BLEUnlock = types.BoolValue(au.BLEUnlock)
	state.EntryCode = optString(au.EntryCode, state.EntryCode)
	state.StartDate = optString(au.StartDate, state.StartDate)
	state.EndDate = optString(au.EndDate, state.EndDate)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *accessUserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan accessUserModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.sync(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error updating Verkada access user", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessUserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accessUserModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	uid := state.UserID.ValueString()
	_ = r.client.SetAccessUserBLE(ctx, uid, false)
	_ = r.client.DeleteAccessUserEntryCode(ctx, uid)
}

func (r *accessUserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("user_id"), req.ID)...)
}
