package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	verkada "github.com/taromurata/terraform-provider-verkada/internal/client"
)

// ==================== verkada_camera_sites ====================

type cameraSitesDataSource struct{ client *verkada.Client }
type cameraSitesDataModel struct {
	Sites []struct {
		SiteID       types.String `tfsdk:"site_id"`
		Name         types.String `tfsdk:"name"`
		ParentSiteID types.String `tfsdk:"parent_site_id"`
		Path         types.String `tfsdk:"path"`
	} `tfsdk:"sites"`
}

func NewCameraSitesDataSource() datasource.DataSource { return &cameraSitesDataSource{} }

func (d *cameraSitesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_camera_sites"
}

func (d *cameraSitesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all camera sites in the Verkada Command organization.",
		Attributes: map[string]schema.Attribute{
			"sites": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"site_id":        schema.StringAttribute{Computed: true},
						"name":           schema.StringAttribute{Computed: true},
						"parent_site_id": schema.StringAttribute{Computed: true},
						"path":           schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *cameraSitesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		d.client = req.ProviderData.(*verkada.Client)
	}
}

func (d *cameraSitesDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	items, err := d.client.ListCameraSites(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing camera sites", err.Error())
		return
	}
	var out cameraSitesDataModel
	for _, s := range items {
		out.Sites = append(out.Sites, struct {
			SiteID       types.String `tfsdk:"site_id"`
			Name         types.String `tfsdk:"name"`
			ParentSiteID types.String `tfsdk:"parent_site_id"`
			Path         types.String `tfsdk:"path"`
		}{
			SiteID:       types.StringValue(s.SiteID),
			Name:         types.StringValue(s.Name),
			ParentSiteID: types.StringValue(s.ParentSiteID),
			Path:         types.StringValue(s.Path),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &out)...)
}

// ==================== verkada_cameras ====================

type camerasDataSource struct{ client *verkada.Client }
type camerasDataModel struct {
	Cameras []struct {
		CameraID types.String `tfsdk:"camera_id"`
		Name     types.String `tfsdk:"name"`
		Model    types.String `tfsdk:"model"`
		Serial   types.String `tfsdk:"serial"`
		SiteID   types.String `tfsdk:"site_id"`
		SiteName types.String `tfsdk:"site_name"`
		Status   types.String `tfsdk:"status"`
	} `tfsdk:"cameras"`
}

func NewCamerasDataSource() datasource.DataSource { return &camerasDataSource{} }

func (d *camerasDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cameras"
}

func (d *camerasDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all cameras in the Verkada Command organization.",
		Attributes: map[string]schema.Attribute{
			"cameras": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"camera_id": schema.StringAttribute{Computed: true},
						"name":      schema.StringAttribute{Computed: true},
						"model":     schema.StringAttribute{Computed: true},
						"serial":    schema.StringAttribute{Computed: true},
						"site_id":   schema.StringAttribute{Computed: true},
						"site_name": schema.StringAttribute{Computed: true},
						"status":    schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *camerasDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		d.client = req.ProviderData.(*verkada.Client)
	}
}

func (d *camerasDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	items, err := d.client.ListCameras(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing cameras", err.Error())
		return
	}
	var out camerasDataModel
	for _, c := range items {
		out.Cameras = append(out.Cameras, struct {
			CameraID types.String `tfsdk:"camera_id"`
			Name     types.String `tfsdk:"name"`
			Model    types.String `tfsdk:"model"`
			Serial   types.String `tfsdk:"serial"`
			SiteID   types.String `tfsdk:"site_id"`
			SiteName types.String `tfsdk:"site_name"`
			Status   types.String `tfsdk:"status"`
		}{
			CameraID: types.StringValue(c.CameraID),
			Name:     types.StringValue(c.Name),
			Model:    types.StringValue(c.Model),
			Serial:   types.StringValue(c.Serial),
			SiteID:   types.StringValue(c.SiteID),
			SiteName: types.StringValue(c.SiteName),
			Status:   types.StringValue(c.Status),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &out)...)
}

// ==================== verkada_access_doors ====================

type accessDoorsDataSource struct{ client *verkada.Client }
type accessDoorsDataModel struct {
	Doors []struct {
		DoorID   types.String `tfsdk:"door_id"`
		Name     types.String `tfsdk:"name"`
		SiteID   types.String `tfsdk:"site_id"`
		SiteName types.String `tfsdk:"site_name"`
		ACUName  types.String `tfsdk:"acu_name"`
	} `tfsdk:"doors"`
}

func NewAccessDoorsDataSource() datasource.DataSource { return &accessDoorsDataSource{} }

func (d *accessDoorsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_doors"
}

func (d *accessDoorsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all Access Control doors in the Verkada Command organization.",
		Attributes: map[string]schema.Attribute{
			"doors": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"door_id":   schema.StringAttribute{Computed: true},
						"name":      schema.StringAttribute{Computed: true},
						"site_id":   schema.StringAttribute{Computed: true},
						"site_name": schema.StringAttribute{Computed: true},
						"acu_name":  schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *accessDoorsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		d.client = req.ProviderData.(*verkada.Client)
	}
}

func (d *accessDoorsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	items, err := d.client.ListAccessDoors(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing access doors", err.Error())
		return
	}
	var out accessDoorsDataModel
	for _, dr := range items {
		sid, sname := "", ""
		if dr.Site != nil {
			sid = dr.Site.SiteID
			sname = dr.Site.Name
		}
		out.Doors = append(out.Doors, struct {
			DoorID   types.String `tfsdk:"door_id"`
			Name     types.String `tfsdk:"name"`
			SiteID   types.String `tfsdk:"site_id"`
			SiteName types.String `tfsdk:"site_name"`
			ACUName  types.String `tfsdk:"acu_name"`
		}{
			DoorID:   types.StringValue(dr.DoorID),
			Name:     types.StringValue(dr.Name),
			SiteID:   types.StringValue(sid),
			SiteName: types.StringValue(sname),
			ACUName:  types.StringValue(dr.ACUName),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &out)...)
}

// ==================== verkada_guest_sites ====================

type guestSitesDataSource struct{ client *verkada.Client }
type guestSitesDataModel struct {
	Sites []struct {
		SiteID   types.String `tfsdk:"site_id"`
		SiteName types.String `tfsdk:"site_name"`
		OrgID    types.String `tfsdk:"org_id"`
	} `tfsdk:"sites"`
}

func NewGuestSitesDataSource() datasource.DataSource { return &guestSitesDataSource{} }

func (d *guestSitesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_guest_sites"
}

func (d *guestSitesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all Guest sites in the Verkada Command organization.",
		Attributes: map[string]schema.Attribute{
			"sites": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"site_id":   schema.StringAttribute{Computed: true},
						"site_name": schema.StringAttribute{Computed: true},
						"org_id":    schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *guestSitesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		d.client = req.ProviderData.(*verkada.Client)
	}
}

func (d *guestSitesDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	items, err := d.client.ListGuestSites(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing guest sites", err.Error())
		return
	}
	var out guestSitesDataModel
	for _, gs := range items {
		out.Sites = append(out.Sites, struct {
			SiteID   types.String `tfsdk:"site_id"`
			SiteName types.String `tfsdk:"site_name"`
			OrgID    types.String `tfsdk:"org_id"`
		}{
			SiteID:   types.StringValue(gs.SiteID),
			SiteName: types.StringValue(gs.SiteName),
			OrgID:    types.StringValue(gs.OrgID),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &out)...)
}

// ==================== verkada_environment_sensors ====================

type envSensorsDataSource struct{ client *verkada.Client }
type envSensorsDataModel struct {
	Sensors []struct {
		DeviceID     types.String `tfsdk:"device_id"`
		DeviceName   types.String `tfsdk:"device_name"`
		DeviceSerial types.String `tfsdk:"device_serial"`
		Model        types.String `tfsdk:"model"`
		IsOnline     types.Bool   `tfsdk:"is_online"`
	} `tfsdk:"sensors"`
}

func NewEnvironmentSensorsDataSource() datasource.DataSource { return &envSensorsDataSource{} }

func (d *envSensorsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_environment_sensors"
}

func (d *envSensorsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all environmental sensors in the Verkada Command organization.",
		Attributes: map[string]schema.Attribute{
			"sensors": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"device_id":     schema.StringAttribute{Computed: true},
						"device_name":   schema.StringAttribute{Computed: true},
						"device_serial": schema.StringAttribute{Computed: true},
						"model":         schema.StringAttribute{Computed: true},
						"is_online":     schema.BoolAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *envSensorsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		d.client = req.ProviderData.(*verkada.Client)
	}
}

func (d *envSensorsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	items, err := d.client.ListEnvironmentSensors(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing environment sensors", err.Error())
		return
	}
	var out envSensorsDataModel
	for _, s := range items {
		out.Sensors = append(out.Sensors, struct {
			DeviceID     types.String `tfsdk:"device_id"`
			DeviceName   types.String `tfsdk:"device_name"`
			DeviceSerial types.String `tfsdk:"device_serial"`
			Model        types.String `tfsdk:"model"`
			IsOnline     types.Bool   `tfsdk:"is_online"`
		}{
			DeviceID:     types.StringValue(s.DeviceID),
			DeviceName:   types.StringValue(s.DeviceName),
			DeviceSerial: types.StringValue(s.DeviceSerial),
			Model:        types.StringValue(s.Model),
			IsOnline:     types.BoolValue(s.IsOnline),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &out)...)
}

// ==================== verkada_viewing_stations ====================

type viewingStationsDataSource struct{ client *verkada.Client }
type viewingStationsDataModel struct {
	ViewingStations []struct {
		DeviceID            types.String `tfsdk:"device_id"`
		Name                types.String `tfsdk:"name"`
		ClaimedSerialNumber types.String `tfsdk:"claimed_serial_number"`
		LastStatus          types.String `tfsdk:"last_status"`
		SiteID              types.String `tfsdk:"site_id"`
	} `tfsdk:"viewing_stations"`
}

func NewViewingStationsDataSource() datasource.DataSource { return &viewingStationsDataSource{} }

func (d *viewingStationsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_viewing_stations"
}

func (d *viewingStationsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all Viewing Stations in the Verkada Command organization.",
		Attributes: map[string]schema.Attribute{
			"viewing_stations": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"device_id":             schema.StringAttribute{Computed: true},
						"name":                  schema.StringAttribute{Computed: true},
						"claimed_serial_number": schema.StringAttribute{Computed: true},
						"last_status":           schema.StringAttribute{Computed: true},
						"site_id":               schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *viewingStationsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		d.client = req.ProviderData.(*verkada.Client)
	}
}

func (d *viewingStationsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	items, err := d.client.ListViewingStations(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing viewing stations", err.Error())
		return
	}
	var out viewingStationsDataModel
	for _, v := range items {
		out.ViewingStations = append(out.ViewingStations, struct {
			DeviceID            types.String `tfsdk:"device_id"`
			Name                types.String `tfsdk:"name"`
			ClaimedSerialNumber types.String `tfsdk:"claimed_serial_number"`
			LastStatus          types.String `tfsdk:"last_status"`
			SiteID              types.String `tfsdk:"site_id"`
		}{
			DeviceID:            types.StringValue(v.DeviceID),
			Name:                types.StringValue(v.Name),
			ClaimedSerialNumber: types.StringValue(v.ClaimedSerialNumber),
			LastStatus:          types.StringValue(v.LastStatus),
			SiteID:              types.StringValue(v.SiteID),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &out)...)
}
