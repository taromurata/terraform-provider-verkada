package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	verkada "github.com/taromurata/terraform-provider-verkada/internal/client"
)

var (
	_ provider.Provider              = &VerkadaProvider{}
	_ provider.ProviderWithFunctions = &VerkadaProvider{}
)

type VerkadaProvider struct {
	version string
}

type verkadaProviderModel struct {
	APIKey      types.String `tfsdk:"api_key"`
	AudioAPIKey types.String `tfsdk:"audio_api_key"`
	Region      types.String `tfsdk:"region"`
	BaseURL     types.String `tfsdk:"base_url"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &VerkadaProvider{version: version}
	}
}

func (p *VerkadaProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "verkada"
	resp.Version = p.version
}

func (p *VerkadaProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Terraform provider for managing Verkada Command organization configuration via the Verkada v2 Public API, including Day-0 generic API resource/data-source escape hatches.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Description: "Verkada Command API key (falls back to VERKADA_API_KEY env var).",
				Optional:    true,
				Sensitive:   true,
			},
			"audio_api_key": schema.StringAttribute{
				Description: "Optional dedicated Camera Audio API key (falls back to VERKADA_AUDIO_API_KEY env var).",
				Optional:    true,
				Sensitive:   true,
			},
			"region": schema.StringAttribute{
				Description: "Verkada API region: us, us-oh, eu, au, gov (falls back to VERKADA_REGION env var, default 'us').",
				Optional:    true,
			},
			"base_url": schema.StringAttribute{
				Description: "Optional explicit API base URL override (falls back to VERKADA_BASE_URL env var).",
				Optional:    true,
			},
		},
	}
}

func (p *VerkadaProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg verkadaProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := firstNonEmpty(cfg.APIKey.ValueString(), os.Getenv("VERKADA_API_KEY"))
	audioKey := firstNonEmpty(cfg.AudioAPIKey.ValueString(), os.Getenv("VERKADA_AUDIO_API_KEY"))
	region := firstNonEmpty(cfg.Region.ValueString(), os.Getenv("VERKADA_REGION"), "us")
	baseURL := firstNonEmpty(cfg.BaseURL.ValueString(), os.Getenv("VERKADA_BASE_URL"))

	if apiKey == "" {
		resp.Diagnostics.AddError("Missing Verkada API Key", "Set api_key in the verkada provider block or export VERKADA_API_KEY.")
		return
	}

	client, err := verkada.NewClient(verkada.ClientConfig{
		APIKey:      apiKey,
		AudioAPIKey: audioKey,
		Region:      region,
		BaseURL:     baseURL,
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to create Verkada API client", err.Error())
		return
	}

	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *VerkadaProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		// Core & Access Users + Credentials
		NewUserResource,
		NewAccessUserResource,
		NewAccessCardResource,
		NewAccessLicensePlateResource,
		NewAccessMFACodeResource,
		NewAccessQRCodeResource,
		// Access Groups, Levels, Schedules, Calendars & Scenarios
		NewAccessGroupResource,
		NewAccessLevelResource,
		NewAccessScheduleEventResource,
		NewExceptionCalendarResource,
		NewCalendarExceptionResource,
		NewAccessScenarioStateResource,
		// Cameras, LPR, People & Helix
		NewHelixEventTypeResource,
		NewHelixEventResource,
		NewLPRPlateResource,
		NewPersonOfInterestResource,
		NewCameraCloudBackupResource,
		NewCameraAudioResource,
		NewCameraMQTTConfigResource,
		// Guest
		NewGuestDenyListResource,
		NewGuestApprovedListMemberResource,
		NewGuestEventResource,
		// Day-0 Generic Escape-Hatch for ANY future Verkada API endpoint
		NewAPIGenericResource,
	}
}

func (p *VerkadaProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		// Core Inventory
		NewCameraSitesDataSource,
		NewCamerasDataSource,
		NewAccessDoorsDataSource,
		NewGuestSitesDataSource,
		NewEnvironmentSensorsDataSource,
		NewViewingStationsDataSource,
		// Extended Inventory & Configuration Reads
		NewAccessUsersDataSource,
		NewAccessGroupsDataSource,
		NewAccessLevelsDataSource,
		NewExceptionCalendarsDataSource,
		NewAccessScenariosDataSource,
		NewHelixEventTypesDataSource,
		NewLPRPlatesOfInterestDataSource,
		NewLPRZonesDataSource,
		NewPersonsOfInterestDataSource,
		NewPeopleListsDataSource,
		NewSmartListsDataSource,
		NewCameraPTZPresetsDataSource,
		NewOccupancyTrendsCamerasDataSource,
		NewOperationalDashboardsDataSource,
		NewGuestTypesDataSource,
		NewGuestHostsDataSource,
		NewGuestApprovedListsDataSource,
		// Day-0 Generic Escape-Hatch for ANY future Verkada GET/POST read endpoint
		NewAPIGenericDataSource,
	}
}

func (p *VerkadaProvider) Functions(_ context.Context) []func() function.Function {
	return []func() function.Function{
		NewRegionURLFunction,
		NewMapIDFunction,
		NewMapIDsFunction,
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
