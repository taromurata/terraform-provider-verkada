package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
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

// ==================== verkada_access_group ====================

var (
	_ resource.Resource                = &accessGroupResource{}
	_ resource.ResourceWithConfigure   = &accessGroupResource{}
	_ resource.ResourceWithImportState = &accessGroupResource{}
)

type accessGroupResource struct {
	client *verkada.Client
}

type accessGroupModel struct {
	ID      types.String `tfsdk:"id"`
	Name    types.String `tfsdk:"name"`
	UserIDs types.Set    `tfsdk:"user_ids"`
}

func NewAccessGroupResource() resource.Resource { return &accessGroupResource{} }

func (r *accessGroupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_group"
}

func (r *accessGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Verkada Access Group and its member user IDs.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"user_ids": schema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
			},
		},
	}
}

func (r *accessGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *accessGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreateAccessGroup(ctx, plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error creating Verkada access group", err.Error())
		return
	}
	plan.ID = types.StringValue(created.GroupID)

	var desired []string
	if !plan.UserIDs.IsNull() && !plan.UserIDs.IsUnknown() {
		resp.Diagnostics.Append(plan.UserIDs.ElementsAs(ctx, &desired, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if len(desired) > 0 {
			if _, err := r.client.AddUsersToAccessGroup(ctx, created.GroupID, desired); err != nil {
				resp.Diagnostics.AddError("Error adding users to access group", err.Error())
				return
			}
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state accessGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	g, err := r.client.GetAccessGroup(ctx, state.ID.ValueString())
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading access group", err.Error())
		return
	}
	state.ID = types.StringValue(g.GroupID)
	state.Name = types.StringValue(g.Name)
	setVal, diags := types.SetValueFrom(ctx, types.StringType, g.UserIDs)
	resp.Diagnostics.Append(diags...)
	state.UserIDs = setVal
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *accessGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state accessGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var oldUsers, newUsers []string
	if !state.UserIDs.IsNull() {
		resp.Diagnostics.Append(state.UserIDs.ElementsAs(ctx, &oldUsers, false)...)
	}
	if !plan.UserIDs.IsNull() {
		resp.Diagnostics.Append(plan.UserIDs.ElementsAs(ctx, &newUsers, false)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	oldSet := toBoolMap(oldUsers)
	newSet := toBoolMap(newUsers)

	var toAdd []string
	for u := range newSet {
		if !oldSet[u] {
			toAdd = append(toAdd, u)
		}
	}
	if len(toAdd) > 0 {
		if _, err := r.client.AddUsersToAccessGroup(ctx, state.ID.ValueString(), toAdd); err != nil {
			resp.Diagnostics.AddError("Error adding users to access group", err.Error())
			return
		}
	}
	for u := range oldSet {
		if !newSet[u] {
			if err := r.client.RemoveUserFromAccessGroup(ctx, state.ID.ValueString(), u); err != nil && !verkada.IsNotFound(err) {
				resp.Diagnostics.AddError("Error removing user from access group", err.Error())
				return
			}
		}
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accessGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteAccessGroup(ctx, state.ID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting access group", err.Error())
	}
}

func (r *accessGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// ==================== verkada_access_level ====================

var (
	_ resource.Resource                = &accessLevelResource{}
	_ resource.ResourceWithConfigure   = &accessLevelResource{}
	_ resource.ResourceWithImportState = &accessLevelResource{}
)

type accessLevelResource struct {
	client *verkada.Client
}

type scheduleEventModel struct {
	StartTime  types.String `tfsdk:"start_time"`
	EndTime    types.String `tfsdk:"end_time"`
	DoorStatus types.String `tfsdk:"door_status"`
	Frequency  types.String `tfsdk:"frequency"`
	Interval   types.Int64  `tfsdk:"interval"`
	ByDay      types.List   `tfsdk:"by_day"`
}

type accessLevelModel struct {
	ID             types.String         `tfsdk:"id"`
	Name           types.String         `tfsdk:"name"`
	Sites          types.Set            `tfsdk:"sites"`
	Doors          types.Set            `tfsdk:"doors"`
	AccessGroups   types.Set            `tfsdk:"access_groups"`
	ScheduleEvents []scheduleEventModel `tfsdk:"schedule_events"`
}

func NewAccessLevelResource() resource.Resource { return &accessLevelResource{} }

func (r *accessLevelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_level"
}

func (r *accessLevelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Verkada Access Level and its weekly schedule windows.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name":          schema.StringAttribute{Required: true},
			"sites":         schema.SetAttribute{ElementType: types.StringType, Required: true},
			"doors":         schema.SetAttribute{ElementType: types.StringType, Required: true},
			"access_groups": schema.SetAttribute{ElementType: types.StringType, Optional: true},
			"schedule_events": schema.ListNestedAttribute{
				Optional: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"start_time":  schema.StringAttribute{Required: true},
						"end_time":    schema.StringAttribute{Required: true},
						"door_status": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("access_granted")},
						"frequency":   schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("weekly")},
						"interval":    schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(1)},
						"by_day":      schema.ListAttribute{ElementType: types.StringType, Required: true},
					},
				},
			},
		},
	}
}

func (r *accessLevelResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *accessLevelResource) buildAPIModel(ctx context.Context, m accessLevelModel) (verkada.AccessLevel, error) {
	var sites, doors, groups []string
	_ = m.Sites.ElementsAs(ctx, &sites, false)
	_ = m.Doors.ElementsAs(ctx, &doors, false)
	if !m.AccessGroups.IsNull() {
		_ = m.AccessGroups.ElementsAs(ctx, &groups, false)
	}
	events := make([]verkada.AccessScheduleEvent, 0, len(m.ScheduleEvents))
	for _, ev := range m.ScheduleEvents {
		var days []string
		_ = ev.ByDay.ElementsAs(ctx, &days, false)
		status := ev.DoorStatus.ValueString()
		if status == "" {
			status = "access_granted"
		}
		freq := ev.Frequency.ValueString()
		if freq == "" {
			freq = "weekly"
		}
		interval := int(ev.Interval.ValueInt64())
		if interval <= 0 {
			interval = 1
		}
		events = append(events, verkada.AccessScheduleEvent{
			DoorStatus: status,
			StartTime:  ev.StartTime.ValueString(),
			EndTime:    ev.EndTime.ValueString(),
			RecurrenceRule: verkada.AccessScheduleRecurrenceRule{
				Frequency: freq,
				Interval:  interval,
				ByDay:     days,
			},
		})
	}
	return verkada.AccessLevel{
		Name:                 m.Name.ValueString(),
		Sites:                sites,
		Doors:                doors,
		AccessGroups:         groups,
		AccessScheduleEvents: events,
	}, nil
}

func (r *accessLevelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessLevelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	apiReq, _ := r.buildAPIModel(ctx, plan)
	created, err := r.client.CreateAccessLevel(ctx, apiReq)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Verkada access level", err.Error())
		return
	}
	plan.ID = types.StringValue(created.AccessLevelID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessLevelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state accessLevelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	lv, err := r.client.GetAccessLevel(ctx, state.ID.ValueString())
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Verkada access level", err.Error())
		return
	}
	state.ID = types.StringValue(lv.AccessLevelID)
	state.Name = types.StringValue(lv.Name)
	sVal, d1 := types.SetValueFrom(ctx, types.StringType, lv.Sites)
	drVal, d2 := types.SetValueFrom(ctx, types.StringType, lv.Doors)
	gVal, d3 := types.SetValueFrom(ctx, types.StringType, lv.AccessGroups)
	resp.Diagnostics.Append(d1...)
	resp.Diagnostics.Append(d2...)
	resp.Diagnostics.Append(d3...)
	state.Sites = sVal
	state.Doors = drVal
	state.AccessGroups = gVal

	evs := make([]scheduleEventModel, 0, len(lv.AccessScheduleEvents))
	for _, ev := range lv.AccessScheduleEvents {
		byDay, dd := types.ListValueFrom(ctx, types.StringType, ev.RecurrenceRule.ByDay)
		resp.Diagnostics.Append(dd...)
		status := ev.DoorStatus
		if status == "" {
			status = "access_granted"
		}
		freq := ev.RecurrenceRule.Frequency
		if freq == "" {
			freq = "weekly"
		}
		interval := ev.RecurrenceRule.Interval
		if interval <= 0 {
			interval = 1
		}
		evs = append(evs, scheduleEventModel{
			StartTime:  types.StringValue(ev.StartTime),
			EndTime:    types.StringValue(ev.EndTime),
			DoorStatus: types.StringValue(status),
			Frequency:  types.StringValue(freq),
			Interval:   types.Int64Value(int64(interval)),
			ByDay:      byDay,
		})
	}
	state.ScheduleEvents = evs
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *accessLevelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state accessLevelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	apiReq, _ := r.buildAPIModel(ctx, plan)
	updated, err := r.client.UpdateAccessLevel(ctx, state.ID.ValueString(), apiReq)
	if err != nil {
		resp.Diagnostics.AddError("Error updating Verkada access level", err.Error())
		return
	}
	// Reconcile schedule events by replacing existing ones
	for _, existing := range updated.AccessScheduleEvents {
		if existing.AccessScheduleEventID != "" {
			_ = r.client.DeleteAccessScheduleEvent(ctx, state.ID.ValueString(), existing.AccessScheduleEventID)
		}
	}
	for _, ev := range apiReq.AccessScheduleEvents {
		if _, err := r.client.CreateAccessScheduleEvent(ctx, state.ID.ValueString(), ev); err != nil {
			resp.Diagnostics.AddError("Error creating schedule event", err.Error())
			return
		}
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *accessLevelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accessLevelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteAccessLevel(ctx, state.ID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting access level", err.Error())
	}
}

func (r *accessLevelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// ==================== verkada_exception_calendar ====================

var (
	_ resource.Resource                = &exceptionCalendarResource{}
	_ resource.ResourceWithConfigure   = &exceptionCalendarResource{}
	_ resource.ResourceWithImportState = &exceptionCalendarResource{}
)

type exceptionCalendarResource struct {
	client *verkada.Client
}

type exceptionRecurrenceModel struct {
	Frequency types.String `tfsdk:"frequency"`
	Interval  types.Int64  `tfsdk:"interval"`
	ByDay     types.List   `tfsdk:"by_day"`
	Until     types.String `tfsdk:"until"`
}

type doorExceptionModel struct {
	Date           types.String              `tfsdk:"date"`
	DoorStatus     types.String              `tfsdk:"door_status"`
	AllDayDefault  types.Bool                `tfsdk:"all_day_default"`
	StartTime      types.String              `tfsdk:"start_time"`
	EndTime        types.String              `tfsdk:"end_time"`
	DoubleBadge    types.Bool                `tfsdk:"double_badge"`
	FirstPersonIn  types.Bool                `tfsdk:"first_person_in"`
	RecurrenceRule *exceptionRecurrenceModel `tfsdk:"recurrence_rule"`
}

type exceptionCalendarModel struct {
	ID         types.String         `tfsdk:"id"`
	Name       types.String         `tfsdk:"name"`
	Doors      types.Set            `tfsdk:"doors"`
	Exceptions []doorExceptionModel `tfsdk:"exceptions"`
}

func NewExceptionCalendarResource() resource.Resource { return &exceptionCalendarResource{} }

func (r *exceptionCalendarResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_exception_calendar"
}

func (r *exceptionCalendarResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Verkada Door Exception Calendar.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name":  schema.StringAttribute{Required: true},
			"doors": schema.SetAttribute{ElementType: types.StringType, Optional: true},
			"exceptions": schema.ListNestedAttribute{
				Optional: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"date":            schema.StringAttribute{Required: true},
						"door_status":     schema.StringAttribute{Required: true},
						"all_day_default": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
						"start_time":      schema.StringAttribute{Optional: true},
						"end_time":        schema.StringAttribute{Optional: true},
						"double_badge":    schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
						"first_person_in": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
						"recurrence_rule": schema.SingleNestedAttribute{
							Optional: true,
							Attributes: map[string]schema.Attribute{
								"frequency": schema.StringAttribute{Required: true},
								"interval":  schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(1)},
								"by_day":    schema.ListAttribute{ElementType: types.StringType, Optional: true},
								"until":     schema.StringAttribute{Optional: true},
							},
						},
					},
				},
			},
		},
	}
}

func (r *exceptionCalendarResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*verkada.Client)
	}
}

func (r *exceptionCalendarResource) toAPI(ctx context.Context, m exceptionCalendarModel) verkada.ExceptionCalendar {
	var doors []string
	if !m.Doors.IsNull() {
		_ = m.Doors.ElementsAs(ctx, &doors, false)
	}
	exs := make([]verkada.DoorException, 0, len(m.Exceptions))
	for _, ex := range m.Exceptions {
		de := verkada.DoorException{
			Date:          ex.Date.ValueString(),
			DoorStatus:    ex.DoorStatus.ValueString(),
			AllDayDefault: ex.AllDayDefault.ValueBool(),
			StartTime:     ex.StartTime.ValueString(),
			EndTime:       ex.EndTime.ValueString(),
			DoubleBadge:   ex.DoubleBadge.ValueBool(),
			FirstPersonIn: ex.FirstPersonIn.ValueBool(),
		}
		if ex.RecurrenceRule != nil {
			var byDay []string
			if !ex.RecurrenceRule.ByDay.IsNull() {
				_ = ex.RecurrenceRule.ByDay.ElementsAs(ctx, &byDay, false)
			}
			interval := int(ex.RecurrenceRule.Interval.ValueInt64())
			if interval <= 0 {
				interval = 1
			}
			de.RecurrenceRule = &verkada.ExceptionRecurrenceRule{
				Frequency: ex.RecurrenceRule.Frequency.ValueString(),
				Interval:  interval,
				ByDay:     byDay,
				Until:     ex.RecurrenceRule.Until.ValueString(),
			}
		}
		exs = append(exs, de)
	}
	return verkada.ExceptionCalendar{
		Name:       m.Name.ValueString(),
		Doors:      doors,
		Exceptions: exs,
	}
}

func (r *exceptionCalendarResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan exceptionCalendarModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreateExceptionCalendar(ctx, r.toAPI(ctx, plan))
	if err != nil {
		resp.Diagnostics.AddError("Error creating exception calendar", err.Error())
		return
	}
	plan.ID = types.StringValue(created.CalendarID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *exceptionCalendarResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state exceptionCalendarModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	cal, err := r.client.GetExceptionCalendar(ctx, state.ID.ValueString())
	if err != nil {
		if verkada.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading exception calendar", err.Error())
		return
	}
	state.ID = types.StringValue(cal.CalendarID)
	state.Name = types.StringValue(cal.Name)
	dSet, diags := types.SetValueFrom(ctx, types.StringType, cal.Doors)
	resp.Diagnostics.Append(diags...)
	state.Doors = dSet
	exs := make([]doorExceptionModel, 0, len(cal.Exceptions))
	for _, ex := range cal.Exceptions {
		m := doorExceptionModel{
			Date:          types.StringValue(ex.Date),
			DoorStatus:    types.StringValue(ex.DoorStatus),
			AllDayDefault: types.BoolValue(ex.AllDayDefault),
			DoubleBadge:   types.BoolValue(ex.DoubleBadge),
			FirstPersonIn: types.BoolValue(ex.FirstPersonIn),
		}
		if ex.StartTime != "" {
			m.StartTime = types.StringValue(ex.StartTime)
		} else {
			m.StartTime = types.StringNull()
		}
		if ex.EndTime != "" {
			m.EndTime = types.StringValue(ex.EndTime)
		} else {
			m.EndTime = types.StringNull()
		}
		if ex.RecurrenceRule != nil {
			byDay, dd := types.ListValueFrom(ctx, types.StringType, ex.RecurrenceRule.ByDay)
			resp.Diagnostics.Append(dd...)
			rr := &exceptionRecurrenceModel{
				Frequency: types.StringValue(ex.RecurrenceRule.Frequency),
				Interval:  types.Int64Value(int64(ex.RecurrenceRule.Interval)),
				ByDay:     byDay,
			}
			if ex.RecurrenceRule.Until != "" {
				rr.Until = types.StringValue(ex.RecurrenceRule.Until)
			} else {
				rr.Until = types.StringNull()
			}
			m.RecurrenceRule = rr
		}
		exs = append(exs, m)
	}
	state.Exceptions = exs
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *exceptionCalendarResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state exceptionCalendarModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if _, err := r.client.ReplaceExceptionCalendar(ctx, state.ID.ValueString(), r.toAPI(ctx, plan)); err != nil {
		resp.Diagnostics.AddError("Error updating exception calendar", err.Error())
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *exceptionCalendarResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state exceptionCalendarModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteExceptionCalendar(ctx, state.ID.ValueString()); err != nil && !verkada.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting exception calendar", err.Error())
	}
}

func (r *exceptionCalendarResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func toBoolMap(items []string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, s := range items {
		m[s] = true
	}
	return m
}
