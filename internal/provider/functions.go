package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types"

	verkada "github.com/taromurata/terraform-provider-verkada/internal/client"
)

// ==================== provider::verkada::region_url ====================

type regionURLFunction struct{}

func NewRegionURLFunction() function.Function { return &regionURLFunction{} }

func (f *regionURLFunction) Metadata(_ context.Context, _ function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = "region_url"
}

func (f *regionURLFunction) Definition(_ context.Context, _ function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = function.Definition{
		Summary:     "Resolves a Verkada service region code to its official Command API base URL.",
		Description: "Maps a short Verkada region code ('us', 'us-oh', 'eu', 'au', 'gov') to its HTTPS base URL.",
		Parameters: []function.Parameter{
			function.StringParameter{
				Name:        "region",
				Description: "Region code (us, us-oh, eu, au, gov).",
			},
		},
		Return: function.StringReturn{},
	}
}

func (f *regionURLFunction) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	var region string
	resp.Error = function.ConcatFuncErrors(resp.Error, req.Arguments.Get(ctx, &region))
	if resp.Error != nil {
		return
	}
	resp.Error = function.ConcatFuncErrors(resp.Error, resp.Result.Set(ctx, verkada.RegionBaseURL(region)))
}

// ==================== provider::verkada::map_id ====================

type mapIDFunction struct{}

func NewMapIDFunction() function.Function { return &mapIDFunction{} }

func (f *mapIDFunction) Metadata(_ context.Context, _ function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = "map_id"
}

func (f *mapIDFunction) Definition(_ context.Context, _ function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = function.Definition{
		Summary:     "Maps a source Verkada org UUID to a target org UUID using an ID mapping table.",
		Description: "Looks up source_id in id_map and returns the mapped target ID, or an empty string if unmapped.",
		Parameters: []function.Parameter{
			function.StringParameter{
				Name:        "source_id",
				Description: "Source organization resource UUID.",
			},
			function.MapParameter{
				Name:        "id_map",
				ElementType: types.StringType,
				Description: "Map of source UUID -> target UUID.",
			},
		},
		Return: function.StringReturn{},
	}
}

func (f *mapIDFunction) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	var srcID string
	var idMap map[string]string
	resp.Error = function.ConcatFuncErrors(resp.Error, req.Arguments.Get(ctx, &srcID, &idMap))
	if resp.Error != nil {
		return
	}
	resp.Error = function.ConcatFuncErrors(resp.Error, resp.Result.Set(ctx, idMap[srcID]))
}

// ==================== provider::verkada::map_ids ====================

type mapIDsFunction struct{}

func NewMapIDsFunction() function.Function { return &mapIDsFunction{} }

func (f *mapIDsFunction) Metadata(_ context.Context, _ function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = "map_ids"
}

func (f *mapIDsFunction) Definition(_ context.Context, _ function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = function.Definition{
		Summary:     "Maps a list of source Verkada org UUIDs to target org UUIDs, omitting unmapped entries.",
		Description: "Translates each source UUID through id_map for cross-org cloning and filters out empty/unmapped values.",
		Parameters: []function.Parameter{
			function.ListParameter{
				Name:        "source_ids",
				ElementType: types.StringType,
				Description: "List of source organization resource UUIDs.",
			},
			function.MapParameter{
				Name:        "id_map",
				ElementType: types.StringType,
				Description: "Map of source UUID -> target UUID.",
			},
		},
		Return: function.ListReturn{ElementType: types.StringType},
	}
}

func (f *mapIDsFunction) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	var srcIDs []string
	var idMap map[string]string
	resp.Error = function.ConcatFuncErrors(resp.Error, req.Arguments.Get(ctx, &srcIDs, &idMap))
	if resp.Error != nil {
		return
	}
	out := make([]string, 0, len(srcIDs))
	for _, id := range srcIDs {
		if mapped := idMap[id]; mapped != "" {
			out = append(out, mapped)
		}
	}
	resp.Error = function.ConcatFuncErrors(resp.Error, resp.Result.Set(ctx, out))
}
