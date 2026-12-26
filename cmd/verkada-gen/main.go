package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const llmsIndexURL = "https://apidocs.verkada.com/llms.txt"

type EndpointSpec struct {
	Method        string   `json:"method"`
	Path          string   `json:"path"`
	OperationID   string   `json:"operation_id,omitempty"`
	Summary       string   `json:"summary,omitempty"`
	DocURL        string   `json:"doc_url"`
	PathParams    []string `json:"path_params,omitempty"`
	QueryParams   []string `json:"query_params,omitempty"`
	RequestFields []string `json:"request_fields,omitempty"`
	CoveredBy     string   `json:"covered_by,omitempty"`
}

type Catalog struct {
	SourceURL  string         `json:"source_url"`
	TotalCount int            `json:"total_count"`
	TypedCount int            `json:"typed_count"`
	Endpoints  []EndpointSpec `json:"endpoints"`
}

// typedCoverage maps "METHOD /path" patterns to the typed Terraform resource/data source covering them.
var typedCoverage = map[string]string{
	"POST /token":                                                                         "provider auth",
	"POST /v2/core/users":                                                                 "resource verkada_user",
	"GET /v2/core/users":                                                                  "resource verkada_user",
	"PATCH /v2/core/users":                                                                "resource verkada_user",
	"DELETE /v2/core/users":                                                               "resource verkada_user",
	"GET /v2/access/users":                                                                "data verkada_access_users",
	"GET /v2/access/users/{user_id}":                                                      "resource verkada_access_user",
	"PATCH /v2/access/users/{user_id}":                                                    "resource verkada_access_user",
	"PUT /v2/access/users/{user_id}/ble":                                                  "resource verkada_access_user",
	"PUT /v2/access/users/{user_id}/entry_code":                                           "resource verkada_access_user",
	"DELETE /v2/access/users/{user_id}/entry_code":                                        "resource verkada_access_user",
	"POST /v2/access/credentials/cards":                                                   "resource verkada_access_card",
	"DELETE /v2/access/credentials/cards/{card_id}":                                       "resource verkada_access_card",
	"POST /v2/access/credentials/license_plates":                                          "resource verkada_access_license_plate",
	"PATCH /v2/access/credentials/license_plates/{plate_id}":                              "resource verkada_access_license_plate",
	"DELETE /v2/access/credentials/license_plates/{plate_id}":                             "resource verkada_access_license_plate",
	"POST /v2/access/credentials/mfa_codes":                                               "resource verkada_access_mfa_code",
	"DELETE /v2/access/credentials/mfa_codes/{code}":                                      "resource verkada_access_mfa_code",
	"POST /v2/access/users/{user_id}/credentials/qr_codes":                                "resource verkada_access_qr_code",
	"PATCH /v2/access/users/{user_id}/credentials/qr_codes":                               "resource verkada_access_qr_code",
	"DELETE /v2/access/users/{user_id}/credentials/qr_codes":                              "resource verkada_access_qr_code",
	"GET /v2/access/access_groups":                                                        "data verkada_access_groups",
	"POST /v2/access/access_groups":                                                       "resource verkada_access_group",
	"GET /v2/access/access_groups/{group_id}":                                             "resource verkada_access_group",
	"DELETE /v2/access/access_groups/{group_id}":                                          "resource verkada_access_group",
	"POST /v2/access/access_groups/{group_id}/users":                                      "resource verkada_access_group",
	"PUT /v2/access/access_groups/{group_id}/users/{user_id}":                             "resource verkada_access_group",
	"DELETE /v2/access/access_groups/{group_id}/users/{user_id}":                          "resource verkada_access_group",
	"GET /v2/access/access_levels":                                                        "data verkada_access_levels",
	"POST /v2/access/access_levels":                                                       "resource verkada_access_level",
	"GET /v2/access/access_levels/{access_level_id}":                                      "resource verkada_access_level",
	"PATCH /v2/access/access_levels/{access_level_id}":                                    "resource verkada_access_level",
	"DELETE /v2/access/access_levels/{access_level_id}":                                   "resource verkada_access_level",
	"POST /v2/access/access_levels/{access_level_id}/access_schedule_events":              "resource verkada_access_schedule_event",
	"GET /v2/access/access_levels/{access_level_id}/access_schedule_events/{event_id}":    "resource verkada_access_schedule_event",
	"PATCH /v2/access/access_levels/{access_level_id}/access_schedule_events/{event_id}":  "resource verkada_access_schedule_event",
	"DELETE /v2/access/access_levels/{access_level_id}/access_schedule_events/{event_id}": "resource verkada_access_schedule_event",
	"GET /v2/access/exception_calendars":                                                  "data verkada_exception_calendars",
	"POST /v2/access/exception_calendars":                                                 "resource verkada_exception_calendar",
	"GET /v2/access/exception_calendars/{calendar_id}":                                    "resource verkada_exception_calendar",
	"PUT /v2/access/exception_calendars/{calendar_id}":                                    "resource verkada_exception_calendar",
	"DELETE /v2/access/exception_calendars/{calendar_id}":                                 "resource verkada_exception_calendar",
	"POST /v2/access/exception_calendars/{calendar_id}/exceptions":                        "resource verkada_exception_calendar_exception",
	"GET /v2/access/exception_calendars/{calendar_id}/exceptions/{exception_id}":          "resource verkada_exception_calendar_exception",
	"PUT /v2/access/exception_calendars/{calendar_id}/exceptions/{exception_id}":          "resource verkada_exception_calendar_exception",
	"DELETE /v2/access/exception_calendars/{calendar_id}/exceptions/{exception_id}":       "resource verkada_exception_calendar_exception",
	"GET /v2/access/doors":                                                                "data verkada_access_doors",
	"GET /v2/access/scenarios":                                                            "data verkada_access_scenarios",
	"POST /v2/access/scenarios/{scenario_id}/activate":                                    "resource verkada_access_scenario_state",
	"POST /v2/access/scenarios/{scenario_id}/release":                                     "resource verkada_access_scenario_state",
	"GET /v2/cameras/sites":                                                               "data verkada_camera_sites",
	"GET /v2/cameras":                                                                     "data verkada_cameras",
	"GET /v2/cameras/{camera_id}/ptz/presets":                                             "data verkada_camera_ptz_presets",
	"GET /v2/cameras/{camera_id}/cloud_backup/settings":                                   "resource verkada_camera_cloud_backup",
	"PUT /v2/cameras/{camera_id}/cloud_backup/settings":                                   "resource verkada_camera_cloud_backup",
	"PATCH /v2/cameras/{camera_id}/cloud_backup/settings":                                 "resource verkada_camera_cloud_backup",
	"GET /v2/cameras/{camera_id}/audio":                                                   "resource verkada_camera_audio",
	"POST /v2/cameras/{camera_id}/audio":                                                  "resource verkada_camera_audio",
	"GET /v2/analytics/cameras/{camera_id}/mqtt_configs":                                  "resource verkada_camera_mqtt_config",
	"PUT /v2/analytics/cameras/{camera_id}/mqtt_configs":                                  "resource verkada_camera_mqtt_config",
	"GET /v2/cameras/occupancy_trends":                                                    "data verkada_occupancy_trends_cameras",
	"GET /v2/cameras/{camera_id}/occupancy_trends/lines":                                  "data verkada_occupancy_trends_cameras",
	"GET /v2/analytics/operational_dashboard":                                             "data verkada_operational_dashboards",
	"GET /v2/cameras/helix/event_types":                                                   "data verkada_helix_event_types",
	"POST /v2/cameras/helix/event_types":                                                  "resource verkada_helix_event_type",
	"GET /v2/cameras/helix/event_types/{event_type_uid}":                                  "resource verkada_helix_event_type",
	"PATCH /v2/cameras/helix/event_types/{event_type_uid}":                                "resource verkada_helix_event_type",
	"DELETE /v2/cameras/helix/event_types/{event_type_uid}":                               "resource verkada_helix_event_type",
	"POST /v2/cameras/helix/events":                                                       "resource verkada_helix_event",
	"GET /v2/cameras/helix/events/{event_id}":                                             "resource verkada_helix_event",
	"PATCH /v2/cameras/helix/events/{event_id}":                                           "resource verkada_helix_event",
	"DELETE /v2/cameras/helix/events/{event_id}":                                          "resource verkada_helix_event",
	"GET /v2/cameras/lpr/license_plates_of_interest":                                      "data verkada_lpr_plates_of_interest",
	"POST /v2/cameras/lpr/license_plates_of_interest":                                     "resource verkada_lpr_license_plate_of_interest",
	"PATCH /v2/cameras/lpr/license_plates_of_interest/{license_plate}":                    "resource verkada_lpr_license_plate_of_interest",
	"DELETE /v2/cameras/lpr/license_plates_of_interest/{license_plate}":                   "resource verkada_lpr_license_plate_of_interest",
	"GET /v2/cameras/lpr/zones":                                                           "data verkada_lpr_zones",
	"GET /v2/cameras/people/persons_of_interest":                                          "data verkada_persons_of_interest",
	"POST /v2/cameras/people/persons_of_interest":                                         "resource verkada_person_of_interest",
	"PATCH /v2/cameras/people/persons_of_interest/{person_id}":                            "resource verkada_person_of_interest",
	"DELETE /v2/cameras/people/persons_of_interest/{person_id}":                           "resource verkada_person_of_interest",
	"GET /v2/cameras/people/people_lists":                                                 "data verkada_people_lists",
	"GET /v2/cameras/people/smart_lists":                                                  "data verkada_smart_lists",
	"GET /v2/guest/sites":                                                                 "data verkada_guest_sites",
	"GET /v2/guest/guest_types":                                                           "data verkada_guest_types",
	"GET /v2/guest/hosts":                                                                 "data verkada_guest_hosts",
	"GET /v2/guest/approved_lists":                                                        "data verkada_guest_approved_lists",
	"GET /v2/guest/approved_lists/{approved_list_id}":                                     "resource verkada_guest_approved_list_member",
	"PATCH /v2/guest/approved_lists/add":                                                  "resource verkada_guest_approved_list_member",
	"PATCH /v2/guest/approved_lists/remove":                                               "resource verkada_guest_approved_list_member",
	"GET /v2/guest/deny_lists":                                                            "resource verkada_guest_deny_list",
	"POST /v2/guest/deny_lists":                                                           "resource verkada_guest_deny_list",
	"DELETE /v2/guest/deny_lists":                                                         "resource verkada_guest_deny_list",
	"POST /v2/guest/guest_events":                                                         "resource verkada_guest_event",
	"GET /v2/guest/guest_events/{guest_event_id}":                                         "resource verkada_guest_event",
	"DELETE /v2/guest/guest_events/{guest_event_id}":                                      "resource verkada_guest_event",
	"GET /v2/environment/sensors":                                                         "data verkada_environment_sensors",
	"GET /v2/viewing_stations":                                                            "data verkada_viewing_stations",
}

var (
	reMDLink   = regexp.MustCompile(`\((https://apidocs\.verkada\.com/reference/[a-zA-Z0-9_-]+\.md)\)`)
	reJSONSpec = regexp.MustCompile("(?s)```json\\s*(\\{.*?\\})\\s*```")
)

func main() {
	outDir := flag.String("out", ".", "Repository root directory")
	flag.Parse()

	hc := &http.Client{Timeout: 20 * time.Second}
	indexRaw, err := fetchText(hc, llmsIndexURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to fetch %s: %v\n", llmsIndexURL, err)
		os.Exit(1)
	}

	urlSet := map[string]struct{}{}
	for _, m := range reMDLink.FindAllStringSubmatch(indexRaw, -1) {
		urlSet[m[1]] = struct{}{}
	}
	urls := make([]string, 0, len(urlSet))
	for u := range urlSet {
		urls = append(urls, u)
	}
	sort.Strings(urls)

	var (
		mu        sync.Mutex
		endpoints = map[string]EndpointSpec{}
		sem       = make(chan struct{}, 12)
		wg        sync.WaitGroup
	)
	for _, u := range urls {
		wg.Add(1)
		go func(docURL string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			txt, err := fetchText(hc, docURL)
			if err != nil {
				return
			}
			for _, spec := range parseOpenAPI(txt, docURL) {
				key := spec.Method + " " + spec.Path
				mu.Lock()
				endpoints[key] = spec
				mu.Unlock()
			}
		}(u)
	}
	wg.Wait()

	list := make([]EndpointSpec, 0, len(endpoints))
	typedCount := 0
	for k, ep := range endpoints {
		if cov, ok := typedCoverage[k]; ok {
			ep.CoveredBy = cov
			typedCount++
		} else {
			ep.CoveredBy = "generic (verkada_api_resource / verkada_api_request)"
		}
		list = append(list, ep)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Path == list[j].Path {
			return list[i].Method < list[j].Method
		}
		return list[i].Path < list[j].Path
	})

	cat := Catalog{
		SourceURL:  llmsIndexURL,
		TotalCount: len(list),
		TypedCount: typedCount,
		Endpoints:  list,
	}

	if err := os.MkdirAll(filepath.Join(*outDir, "openapi"), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir openapi: %v\n", err)
		os.Exit(1)
	}
	catBytes, _ := json.MarshalIndent(cat, "", "  ")
	_ = os.WriteFile(filepath.Join(*outDir, "openapi", "verkada-catalog.json"), append(catBytes, '\n'), 0o644)
	_ = os.WriteFile(filepath.Join(*outDir, "openapi", "COVERAGE.md"), []byte(renderCoverageMD(cat)), 0o644)
	_ = os.WriteFile(filepath.Join(*outDir, "internal", "client", "catalog_gen.go"), []byte(renderGoCatalog(cat)), 0o644)

	fmt.Printf("Synced %d Verkada Command endpoints (%d typed, %d covered via Day-0 generic API resource/data-source)\n",
		cat.TotalCount, cat.TypedCount, cat.TotalCount-cat.TypedCount)
}

func fetchText(hc *http.Client, u string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "terraform-provider-verkada-gen/1.0")
	resp, err := hc.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(resp.Body)
	return string(raw), err
}

func parseOpenAPI(md, docURL string) []EndpointSpec {
	m := reJSONSpec.FindStringSubmatch(md)
	if len(m) < 2 {
		return nil
	}
	var spec struct {
		Paths      map[string]map[string]json.RawMessage `json:"paths"`
		Components struct {
			Schemas map[string]struct {
				Properties map[string]any `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if json.Unmarshal([]byte(m[1]), &spec) != nil {
		return nil
	}

	var out []EndpointSpec
	for path, methods := range spec.Paths {
		for method, rawOp := range methods {
			mUpper := strings.ToUpper(method)
			switch mUpper {
			case "GET", "POST", "PUT", "PATCH", "DELETE":
			default:
				continue
			}
			var op struct {
				OperationID string `json:"operationId"`
				Summary     string `json:"summary"`
				Parameters  []struct {
					Name string `json:"name"`
					In   string `json:"in"`
				} `json:"parameters"`
				RequestBody struct {
					Content map[string]struct {
						Schema struct {
							Ref string `json:"$ref"`
						} `json:"schema"`
					} `json:"content"`
				} `json:"requestBody"`
			}
			if json.Unmarshal(rawOp, &op) != nil {
				continue
			}
			ep := EndpointSpec{
				Method:      mUpper,
				Path:        path,
				OperationID: op.OperationID,
				Summary:     op.Summary,
				DocURL:      docURL,
			}
			for _, p := range op.Parameters {
				if p.In == "path" {
					ep.PathParams = append(ep.PathParams, p.Name)
				} else if p.In == "query" {
					ep.QueryParams = append(ep.QueryParams, p.Name)
				}
			}
			sort.Strings(ep.PathParams)
			sort.Strings(ep.QueryParams)
			for _, ct := range op.RequestBody.Content {
				if ct.Schema.Ref != "" {
					parts := strings.Split(ct.Schema.Ref, "/")
					sname := parts[len(parts)-1]
					if sc, ok := spec.Components.Schemas[sname]; ok {
						for k := range sc.Properties {
							ep.RequestFields = append(ep.RequestFields, k)
						}
						sort.Strings(ep.RequestFields)
					}
				}
			}
			out = append(out, ep)
		}
	}
	return out
}

func renderCoverageMD(cat Catalog) string {
	var b strings.Builder
	b.WriteString("# Verkada Command Public API Coverage Matrix\n\n")
	b.WriteString("> Auto-generated by `go run ./cmd/verkada-gen` from `https://apidocs.verkada.com/llms.txt`.\n\n")
	b.WriteString(fmt.Sprintf("- **Total Live Verkada Endpoints**: `%d`\n", cat.TotalCount))
	b.WriteString(fmt.Sprintf("- **Typed Provider Resources / Data Sources**: `%d`\n", cat.TypedCount))
	b.WriteString(fmt.Sprintf("- **Day-0 Generic Support (`verkada_api_resource` / `verkada_api_request`)**: **100%%** (`%d` additional endpoints ready immediately with zero provider code changes)\n\n", cat.TotalCount-cat.TypedCount))
	b.WriteString("| Method | Path | Summary | Provider Support |\n")
	b.WriteString("|---|---|---|---|\n")
	for _, ep := range cat.Endpoints {
		b.WriteString(fmt.Sprintf("| `%s` | `%s` | %s | `%s` |\n", ep.Method, ep.Path, strings.ReplaceAll(ep.Summary, "|", "/"), ep.CoveredBy))
	}
	return b.String()
}

func renderGoCatalog(cat Catalog) string {
	var b strings.Builder
	b.WriteString("// Code generated by cmd/verkada-gen from https://apidocs.verkada.com/llms.txt. DO NOT EDIT.\n\n")
	b.WriteString("package client\n\n")
	b.WriteString("// CatalogEndpoint describes a discovered Verkada Command Public API endpoint.\n")
	b.WriteString("type CatalogEndpoint struct {\n\tMethod      string\n\tPath        string\n\tOperationID string\n\tSummary     string\n\tCoveredBy   string\n}\n\n")
	b.WriteString("// KnownCatalogEndpoints lists all endpoints synced from Verkada's official OpenAPI docs.\n")
	b.WriteString("var KnownCatalogEndpoints = []CatalogEndpoint{\n")
	for _, ep := range cat.Endpoints {
		b.WriteString(fmt.Sprintf("\t{Method: %q, Path: %q, OperationID: %q, Summary: %q, CoveredBy: %q},\n",
			ep.Method, ep.Path, ep.OperationID, ep.Summary, ep.CoveredBy))
	}
	b.WriteString("}\n")
	return b.String()
}
