package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	verkada "github.com/taromurata/terraform-provider-verkada/internal/client"
)

// Helper for concise JSON-backed list data sources so every Verkada Command inventory
// endpoint is exposed as a typed data source with full structured JSON + item count.
type listJSONDataSource struct {
	client   *verkada.Client
	typeName string
	desc     string
	argName  string // optional required input arg (e.g. "site_id" or "camera_id")
	argDesc  string
	fetcher  func(ctx context.Context, c *verkada.Client, arg string) (any, int, error)
}

type listJSONNoArgModel struct {
	ItemsJSON types.String `tfsdk:"items_json"`
	ItemCount types.Int64  `tfsdk:"item_count"`
}

type listJSONSiteArgModel struct {
	SiteID    types.String `tfsdk:"site_id"`
	ItemsJSON types.String `tfsdk:"items_json"`
	ItemCount types.Int64  `tfsdk:"item_count"`
}

type listJSONCameraArgModel struct {
	CameraID  types.String `tfsdk:"camera_id"`
	ItemsJSON types.String `tfsdk:"items_json"`
	ItemCount types.Int64  `tfsdk:"item_count"`
}

func (d *listJSONDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.typeName
}

func (d *listJSONDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := map[string]schema.Attribute{
		"items_json": schema.StringAttribute{
			Computed:    true,
			Description: "JSON-encoded array of returned items (decode in HCL with jsondecode()).",
		},
		"item_count": schema.Int64Attribute{
			Computed:    true,
			Description: "Total number of items returned.",
		},
	}
	if d.argName != "" {
		attrs[d.argName] = schema.StringAttribute{
			Required:    true,
			Description: d.argDesc,
		}
	}
	resp.Schema = schema.Schema{
		Description: d.desc,
		Attributes:  attrs,
	}
}

func (d *listJSONDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		d.client = req.ProviderData.(*verkada.Client)
	}
}

func (d *listJSONDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var arg string
	switch d.argName {
	case "site_id":
		var m listJSONSiteArgModel
		resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
		if resp.Diagnostics.HasError() {
			return
		}
		arg = m.SiteID.ValueString()
		items, cnt, err := d.fetcher(ctx, d.client, arg)
		if err != nil {
			resp.Diagnostics.AddError("Error reading "+d.typeName, err.Error())
			return
		}
		raw, _ := json.Marshal(items)
		m.ItemsJSON = types.StringValue(string(raw))
		m.ItemCount = types.Int64Value(int64(cnt))
		resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	case "camera_id":
		var m listJSONCameraArgModel
		resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
		if resp.Diagnostics.HasError() {
			return
		}
		arg = m.CameraID.ValueString()
		items, cnt, err := d.fetcher(ctx, d.client, arg)
		if err != nil {
			resp.Diagnostics.AddError("Error reading "+d.typeName, err.Error())
			return
		}
		raw, _ := json.Marshal(items)
		m.ItemsJSON = types.StringValue(string(raw))
		m.ItemCount = types.Int64Value(int64(cnt))
		resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	default:
		var m listJSONNoArgModel
		items, cnt, err := d.fetcher(ctx, d.client, "")
		if err != nil {
			resp.Diagnostics.AddError("Error reading "+d.typeName, err.Error())
			return
		}
		raw, _ := json.Marshal(items)
		m.ItemsJSON = types.StringValue(string(raw))
		m.ItemCount = types.Int64Value(int64(cnt))
		resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	}
}

// --- 17 Additional Inventory Data Sources ---

func NewAccessUsersDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "access_users",
		desc:     "Lists all Access Control users in the Verkada Command organization.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListAccessUsers(ctx, false)
			return items, len(items), err
		},
	}
}

func NewAccessGroupsDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "access_groups",
		desc:     "Lists all Access Groups in the Verkada Command organization.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListAccessGroups(ctx)
			return items, len(items), err
		},
	}
}

func NewAccessLevelsDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "access_levels",
		desc:     "Lists all Access Levels and their weekly schedule events.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListAccessLevels(ctx)
			return items, len(items), err
		},
	}
}

func NewExceptionCalendarsDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "exception_calendars",
		desc:     "Lists all Door Exception Calendars in the Verkada Command organization.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListExceptionCalendars(ctx)
			return items, len(items), err
		},
	}
}

func NewAccessScenariosDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "access_scenarios",
		desc:     "Lists all Access Scenarios (lockdowns) in the Verkada Command organization.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListAccessScenarios(ctx)
			return items, len(items), err
		},
	}
}

func NewHelixEventTypesDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "helix_event_types",
		desc:     "Lists all Verkada Helix event type schemas in the organization.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListHelixEventTypes(ctx)
			return items, len(items), err
		},
	}
}

func NewLPRPlatesOfInterestDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "lpr_plates_of_interest",
		desc:     "Lists all License Plates of Interest in the organization.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListLicensePlatesOfInterest(ctx)
			return items, len(items), err
		},
	}
}

func NewLPRZonesDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "lpr_zones",
		desc:     "Lists all License Plate Recognition (LPR) Zones in the organization.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListLPRZones(ctx)
			return items, len(items), err
		},
	}
}

func NewPersonsOfInterestDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "persons_of_interest",
		desc:     "Lists all Persons of Interest in the organization.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListPersonsOfInterest(ctx)
			return items, len(items), err
		},
	}
}

func NewPeopleListsDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "people_lists",
		desc:     "Lists all People Lists in the organization.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListPeopleLists(ctx)
			return items, len(items), err
		},
	}
}

func NewSmartListsDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "smart_lists",
		desc:     "Lists all Smart Lists in the organization.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListSmartLists(ctx)
			return items, len(items), err
		},
	}
}

func NewCameraPTZPresetsDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "camera_ptz_presets",
		desc:     "Lists all saved PTZ preset positions for a specific camera.",
		argName:  "camera_id",
		argDesc:  "Verkada camera UUID.",
		fetcher: func(ctx context.Context, c *verkada.Client, camID string) (any, int, error) {
			items, err := c.ListCameraPTZPresets(ctx, camID)
			return items, len(items), err
		},
	}
}

func NewOccupancyTrendsCamerasDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "occupancy_trends_cameras",
		desc:     "Lists all cameras with configured Occupancy Trends line presets.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListOccupancyTrendsCameras(ctx)
			return items, len(items), err
		},
	}
}

func NewOperationalDashboardsDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "operational_dashboards",
		desc:     "Lists all Operational Dashboards and their widgets in the organization.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListOperationalDashboards(ctx)
			return items, len(items), err
		},
	}
}

func NewGuestTypesDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "guest_types",
		desc:     "Lists all Guest types configured for a specific Guest site.",
		argName:  "site_id",
		argDesc:  "Verkada Guest site UUID.",
		fetcher: func(ctx context.Context, c *verkada.Client, siteID string) (any, int, error) {
			items, err := c.ListGuestTypes(ctx, siteID)
			return items, len(items), err
		},
	}
}

func NewGuestHostsDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "guest_hosts",
		desc:     "Lists all Guest hosts configured for a specific Guest site.",
		argName:  "site_id",
		argDesc:  "Verkada Guest site UUID.",
		fetcher: func(ctx context.Context, c *verkada.Client, siteID string) (any, int, error) {
			items, err := c.ListGuestHosts(ctx, siteID)
			return items, len(items), err
		},
	}
}

func NewGuestApprovedListsDataSource() datasource.DataSource {
	return &listJSONDataSource{
		typeName: "guest_approved_lists",
		desc:     "Lists all Guest Approved Lists in the organization.",
		fetcher: func(ctx context.Context, c *verkada.Client, _ string) (any, int, error) {
			items, err := c.ListGuestApprovedLists(ctx, "")
			return items, len(items), err
		},
	}
}
