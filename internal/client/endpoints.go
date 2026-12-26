package client

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"net/http"
	"net/url"
)

// ==================== Core Users ====================

func (c *Client) CreateCoreUser(ctx context.Context, req CreateUserRequest) (*CoreUser, error) {
	var out CoreUser
	if err := c.doJSON(ctx, http.MethodPost, "/v2/core/users", nil, req, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetCoreUser(ctx context.Context, userID, externalID string) (*CoreUser, error) {
	q := url.Values{}
	if userID != "" {
		q.Set("user_id", userID)
	} else if externalID != "" {
		q.Set("external_id", externalID)
	}
	var out CoreUser
	if err := c.doJSON(ctx, http.MethodGet, "/v2/core/users", q, nil, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateCoreUser(ctx context.Context, userID, externalID string, req CreateUserRequest) (*CoreUser, error) {
	q := url.Values{}
	if userID != "" {
		q.Set("user_id", userID)
	} else if externalID != "" {
		q.Set("external_id", externalID)
	}
	var out CoreUser
	if err := c.doJSON(ctx, http.MethodPatch, "/v2/core/users", q, req, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteCoreUser(ctx context.Context, userID, externalID string) error {
	q := url.Values{}
	if userID != "" {
		q.Set("user_id", userID)
	} else if externalID != "" {
		q.Set("external_id", externalID)
	}
	return c.doJSON(ctx, http.MethodDelete, "/v2/core/users", q, nil, nil, false)
}

// ==================== Access Users ====================

func (c *Client) ListAccessUsers(ctx context.Context, includeVisitors bool) ([]AccessUserListItem, error) {
	q := url.Values{}
	if includeVisitors {
		q.Set("include_visitors", "true")
	}
	return paginate[AccessUserListItem](ctx, c, "/v2/access/users", q)
}

func (c *Client) GetAccessUser(ctx context.Context, userID string) (*AccessUserDetail, error) {
	var out AccessUserDetail
	if err := c.doJSON(ctx, http.MethodGet, "/v2/access/users/"+url.PathEscape(userID), nil, nil, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) PatchAccessUserDateRange(ctx context.Context, userID, startDate, endDate string) (*AccessUserDetail, error) {
	body := map[string]any{}
	if startDate != "" {
		body["start_date"] = startDate
	} else {
		body["start_date"] = nil
	}
	if endDate != "" {
		body["end_date"] = endDate
	} else {
		body["end_date"] = nil
	}
	var out AccessUserDetail
	if err := c.doJSON(ctx, http.MethodPatch, "/v2/access/users/"+url.PathEscape(userID), nil, body, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) SetAccessUserBLE(ctx context.Context, userID string, active bool) error {
	return c.doJSON(ctx, http.MethodPut, "/v2/access/users/"+url.PathEscape(userID)+"/ble", nil, map[string]bool{"active": active}, nil, false)
}

func (c *Client) SetAccessUserEntryCode(ctx context.Context, userID, entryCode string, override bool) error {
	return c.doJSON(ctx, http.MethodPut, "/v2/access/users/"+url.PathEscape(userID)+"/entry_code", nil, map[string]any{
		"entry_code": entryCode,
		"override":   override,
	}, nil, false)
}

func (c *Client) DeleteAccessUserEntryCode(ctx context.Context, userID string) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/access/users/"+url.PathEscape(userID)+"/entry_code", nil, nil, nil, false)
}

// ==================== Access Groups ====================

func (c *Client) ListAccessGroups(ctx context.Context) ([]AccessGroupItem, error) {
	return paginate[AccessGroupItem](ctx, c, "/v2/access/access_groups", nil)
}

func (c *Client) GetAccessGroup(ctx context.Context, groupID string) (*AccessGroup, error) {
	var out AccessGroup
	if err := c.doJSON(ctx, http.MethodGet, "/v2/access/access_groups/"+url.PathEscape(groupID), nil, nil, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateAccessGroup(ctx context.Context, name string) (*AccessGroup, error) {
	var out AccessGroup
	if err := c.doJSON(ctx, http.MethodPost, "/v2/access/access_groups", nil, map[string]string{"name": name}, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteAccessGroup(ctx context.Context, groupID string) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/access/access_groups/"+url.PathEscape(groupID), nil, nil, nil, false)
}

func (c *Client) AddUsersToAccessGroup(ctx context.Context, groupID string, userIDs []string) (*AccessGroup, error) {
	if len(userIDs) == 0 {
		return c.GetAccessGroup(ctx, groupID)
	}
	var last *AccessGroup
	for i := 0; i < len(userIDs); i += 100 {
		end := i + 100
		if end > len(userIDs) {
			end = len(userIDs)
		}
		var out AccessGroup
		if err := c.doJSON(ctx, http.MethodPost, "/v2/access/access_groups/"+url.PathEscape(groupID)+"/users", nil, map[string][]string{"user_ids": userIDs[i:end]}, &out, false); err != nil {
			return nil, err
		}
		last = &out
	}
	return last, nil
}

func (c *Client) RemoveUserFromAccessGroup(ctx context.Context, groupID, userID string) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/access/access_groups/"+url.PathEscape(groupID)+"/users/"+url.PathEscape(userID), nil, nil, nil, false)
}

// ==================== Access Levels ====================

func (c *Client) ListAccessLevels(ctx context.Context) ([]AccessLevel, error) {
	return paginate[AccessLevel](ctx, c, "/v2/access/access_levels", nil)
}

func (c *Client) GetAccessLevel(ctx context.Context, levelID string) (*AccessLevel, error) {
	var out AccessLevel
	if err := c.doJSON(ctx, http.MethodGet, "/v2/access/access_levels/"+url.PathEscape(levelID), nil, nil, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateAccessLevel(ctx context.Context, req AccessLevel) (*AccessLevel, error) {
	payload := map[string]any{
		"name":                   req.Name,
		"sites":                  nonNilSlice(req.Sites),
		"doors":                  nonNilSlice(req.Doors),
		"access_groups":          nonNilSlice(req.AccessGroups),
		"access_schedule_events": nonNilScheduleEvents(req.AccessScheduleEvents),
	}
	var out AccessLevel
	if err := c.doJSON(ctx, http.MethodPost, "/v2/access/access_levels", nil, payload, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateAccessLevel(ctx context.Context, levelID string, req AccessLevel) (*AccessLevel, error) {
	payload := map[string]any{
		"name":          req.Name,
		"sites":         nonNilSlice(req.Sites),
		"doors":         nonNilSlice(req.Doors),
		"access_groups": nonNilSlice(req.AccessGroups),
	}
	var out AccessLevel
	if err := c.doJSON(ctx, http.MethodPatch, "/v2/access/access_levels/"+url.PathEscape(levelID), nil, payload, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteAccessLevel(ctx context.Context, levelID string) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/access/access_levels/"+url.PathEscape(levelID), nil, nil, nil, false)
}

func (c *Client) CreateAccessScheduleEvent(ctx context.Context, levelID string, ev AccessScheduleEvent) (*AccessScheduleEvent, error) {
	payload := map[string]any{
		"start_time":      ev.StartTime,
		"end_time":        ev.EndTime,
		"recurrence_rule": ev.RecurrenceRule,
	}
	if ev.DoorStatus != "" {
		payload["door_status"] = ev.DoorStatus
	}
	var out AccessScheduleEvent
	if err := c.doJSON(ctx, http.MethodPost, "/v2/access/access_levels/"+url.PathEscape(levelID)+"/access_schedule_events", nil, payload, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteAccessScheduleEvent(ctx context.Context, levelID, eventID string) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/access/access_levels/"+url.PathEscape(levelID)+"/access_schedule_events/"+url.PathEscape(eventID), nil, nil, nil, false)
}

// ==================== Access Exception Calendars ====================

func (c *Client) ListExceptionCalendars(ctx context.Context) ([]ExceptionCalendar, error) {
	return paginate[ExceptionCalendar](ctx, c, "/v2/access/exception_calendars", nil)
}

func (c *Client) GetExceptionCalendar(ctx context.Context, calendarID string) (*ExceptionCalendar, error) {
	var out ExceptionCalendar
	if err := c.doJSON(ctx, http.MethodGet, "/v2/access/exception_calendars/"+url.PathEscape(calendarID), nil, nil, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateExceptionCalendar(ctx context.Context, cal ExceptionCalendar) (*ExceptionCalendar, error) {
	payload := map[string]any{
		"name":       cal.Name,
		"doors":      nonNilSlice(cal.Doors),
		"exceptions": nonNilExceptions(cal.Exceptions),
	}
	var out ExceptionCalendar
	if err := c.doJSON(ctx, http.MethodPost, "/v2/access/exception_calendars", nil, payload, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ReplaceExceptionCalendar(ctx context.Context, calendarID string, cal ExceptionCalendar) (*ExceptionCalendar, error) {
	payload := map[string]any{
		"name":       cal.Name,
		"doors":      nonNilSlice(cal.Doors),
		"exceptions": nonNilExceptions(cal.Exceptions),
	}
	var out ExceptionCalendar
	if err := c.doJSON(ctx, http.MethodPut, "/v2/access/exception_calendars/"+url.PathEscape(calendarID), nil, payload, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteExceptionCalendar(ctx context.Context, calendarID string) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/access/exception_calendars/"+url.PathEscape(calendarID), nil, nil, nil, false)
}

// ==================== Access Doors & Scenarios ====================

func (c *Client) ListAccessDoors(ctx context.Context) ([]AccessDoor, error) {
	return paginate[AccessDoor](ctx, c, "/v2/access/doors", nil)
}

func (c *Client) ListAccessScenarios(ctx context.Context) ([]AccessScenario, error) {
	return paginate[AccessScenario](ctx, c, "/v2/access/scenarios", nil)
}

// ==================== Helix Event Types ====================

func (c *Client) ListHelixEventTypes(ctx context.Context) ([]HelixEventType, error) {
	return paginate[HelixEventType](ctx, c, "/v2/cameras/helix/event_types", nil)
}

func (c *Client) GetHelixEventType(ctx context.Context, uid string) (*HelixEventType, error) {
	var out HelixEventType
	if err := c.doJSON(ctx, http.MethodGet, "/v2/cameras/helix/event_types/"+url.PathEscape(uid), nil, nil, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateHelixEventType(ctx context.Context, name string, schema map[string]string) (*HelixEventType, error) {
	var out HelixEventType
	if err := c.doJSON(ctx, http.MethodPost, "/v2/cameras/helix/event_types", nil, map[string]any{
		"name":         name,
		"event_schema": schema,
	}, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateHelixEventType(ctx context.Context, uid, name string, schema map[string]string) (*HelixEventType, error) {
	var out HelixEventType
	if err := c.doJSON(ctx, http.MethodPatch, "/v2/cameras/helix/event_types/"+url.PathEscape(uid), nil, map[string]any{
		"name":         name,
		"event_schema": schema,
	}, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteHelixEventType(ctx context.Context, uid string) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/cameras/helix/event_types/"+url.PathEscape(uid), nil, nil, nil, false)
}

// ==================== Camera Sites, Cameras & Settings ====================

func (c *Client) ListCameraSites(ctx context.Context) ([]CameraSite, error) {
	return paginate[CameraSite](ctx, c, "/v2/cameras/sites", nil)
}

func (c *Client) ListCameras(ctx context.Context) ([]Camera, error) {
	return paginate[Camera](ctx, c, "/v2/cameras", nil)
}

func (c *Client) GetCloudBackupSettings(ctx context.Context, cameraID string) (*CloudBackupSettings, error) {
	var out CloudBackupSettings
	if err := c.doJSON(ctx, http.MethodGet, "/v2/cameras/"+url.PathEscape(cameraID)+"/cloud_backup/settings", nil, nil, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) PutCloudBackupSettings(ctx context.Context, cameraID string, s CloudBackupSettings) (*CloudBackupSettings, error) {
	payload := map[string]any{
		"enabled":         s.Enabled,
		"backup_days":     nonNilSlice(s.BackupDays),
		"backup_window":   s.BackupWindow,
		"upload_window":   s.UploadWindow,
		"video_quality":   s.VideoQuality,
		"video_to_upload": s.VideoToUpload,
	}
	var out CloudBackupSettings
	if err := c.doJSON(ctx, http.MethodPut, "/v2/cameras/"+url.PathEscape(cameraID)+"/cloud_backup/settings", nil, payload, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetCameraAudio(ctx context.Context, cameraID string) (*CameraAudioStatus, error) {
	var out CameraAudioStatus
	if err := c.doJSON(ctx, http.MethodGet, "/v2/cameras/"+url.PathEscape(cameraID)+"/audio", nil, nil, &out, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) SetCameraAudio(ctx context.Context, cameraID string, enabled bool) error {
	return c.doJSON(ctx, http.MethodPost, "/v2/cameras/"+url.PathEscape(cameraID)+"/audio", nil, map[string]bool{"enabled": enabled}, nil, true)
}

func (c *Client) GetCameraMQTTConfig(ctx context.Context, cameraID string) (*CameraMQTTConfig, error) {
	var out CameraMQTTConfig
	if err := c.doJSON(ctx, http.MethodGet, "/v2/analytics/cameras/"+url.PathEscape(cameraID)+"/mqtt_configs", nil, nil, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) PutCameraMQTTConfig(ctx context.Context, cameraID string, cfg CameraMQTTConfig) (*CameraMQTTConfig, error) {
	payload := map[string]any{
		"broker_host_port": cfg.BrokerHostPort,
		"broker_cert":      cfg.BrokerCert,
	}
	if cfg.ClientUsername != "" {
		payload["client_username"] = cfg.ClientUsername
	}
	if cfg.ClientPassword != "" {
		payload["client_password"] = cfg.ClientPassword
	}
	var out CameraMQTTConfig
	if err := c.doJSON(ctx, http.MethodPut, "/v2/analytics/cameras/"+url.PathEscape(cameraID)+"/mqtt_configs", nil, payload, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListCameraPTZPresets(ctx context.Context, cameraID string) ([]PTZPreset, error) {
	return paginate[PTZPreset](ctx, c, "/v2/cameras/"+url.PathEscape(cameraID)+"/ptz/presets", nil)
}

func (c *Client) ListOccupancyTrendsCameras(ctx context.Context) ([]OccupancyTrendsCameraLines, error) {
	type camItem struct {
		CameraID string `json:"camera_id"`
	}
	cams, err := paginate[camItem](ctx, c, "/v2/cameras/occupancy_trends", nil)
	if err != nil {
		return nil, err
	}
	out := make([]OccupancyTrendsCameraLines, 0, len(cams))
	for _, cam := range cams {
		var lines OccupancyTrendsCameraLines
		if err := c.doJSON(ctx, http.MethodGet, "/v2/cameras/"+url.PathEscape(cam.CameraID)+"/occupancy_trends/lines", nil, nil, &lines, false); err == nil {
			out = append(out, lines)
		}
	}
	return out, nil
}

func (c *Client) ListOperationalDashboards(ctx context.Context) ([]OperationalDashboard, error) {
	return paginate[OperationalDashboard](ctx, c, "/v2/analytics/operational_dashboard", nil)
}

// ==================== Camera LPR & People ====================

func (c *Client) ListLicensePlatesOfInterest(ctx context.Context) ([]LicensePlateOfInterest, error) {
	return paginate[LicensePlateOfInterest](ctx, c, "/v2/cameras/lpr/license_plates_of_interest", nil)
}

func (c *Client) CreateLicensePlateOfInterest(ctx context.Context, plate, description string) (*LicensePlateOfInterest, error) {
	var out LicensePlateOfInterest
	if err := c.doJSON(ctx, http.MethodPost, "/v2/cameras/lpr/license_plates_of_interest", nil, map[string]string{
		"license_plate": plate,
		"description":   description,
	}, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateLicensePlateOfInterest(ctx context.Context, plate, description string) (*LicensePlateOfInterest, error) {
	var out LicensePlateOfInterest
	if err := c.doJSON(ctx, http.MethodPatch, "/v2/cameras/lpr/license_plates_of_interest/"+url.PathEscape(plate), nil, map[string]string{
		"description": description,
	}, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteLicensePlateOfInterest(ctx context.Context, plate string) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/cameras/lpr/license_plates_of_interest/"+url.PathEscape(plate), nil, nil, nil, false)
}

func (c *Client) ListLPRZones(ctx context.Context) ([]LPRZone, error) {
	return paginate[LPRZone](ctx, c, "/v2/cameras/lpr/zones", nil)
}

func (c *Client) ListPersonsOfInterest(ctx context.Context) ([]PersonOfInterest, error) {
	return paginate[PersonOfInterest](ctx, c, "/v2/cameras/people/persons_of_interest", nil)
}

func (c *Client) ListPeopleLists(ctx context.Context) ([]PeopleList, error) {
	return paginate[PeopleList](ctx, c, "/v2/cameras/people/people_lists", nil)
}

func (c *Client) ListSmartLists(ctx context.Context) ([]SmartList, error) {
	return paginate[SmartList](ctx, c, "/v2/cameras/people/smart_lists", nil)
}

// ==================== Guest ====================

func (c *Client) ListGuestSites(ctx context.Context) ([]GuestSite, error) {
	return paginate[GuestSite](ctx, c, "/v2/guest/sites", nil)
}

func (c *Client) ListGuestTypes(ctx context.Context, siteID string) ([]GuestType, error) {
	q := url.Values{}
	q.Set("site_id", siteID)
	items, err := paginate[GuestType](ctx, c, "/v2/guest/guest_types", q)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].SiteID = siteID
	}
	return items, nil
}

func (c *Client) ListGuestHosts(ctx context.Context, siteID string) ([]GuestHost, error) {
	q := url.Values{}
	q.Set("site_id", siteID)
	items, err := paginate[GuestHost](ctx, c, "/v2/guest/hosts", q)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].SiteID = siteID
	}
	return items, nil
}

func (c *Client) ListGuestApprovedLists(ctx context.Context, siteID string) ([]GuestApprovedList, error) {
	q := url.Values{}
	if siteID != "" {
		q.Set("site_id", siteID)
	}
	return paginate[GuestApprovedList](ctx, c, "/v2/guest/approved_lists", q)
}

func (c *Client) ListGuestApprovedListMembers(ctx context.Context, listID string) ([]GuestApprovedListMember, error) {
	var all []GuestApprovedListMember
	cursor := ""
	for page := 0; page < 500; page++ {
		q := url.Values{}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var resp struct {
			People []GuestApprovedListMember `json:"people"`
			Cursor string                    `json:"cursor"`
		}
		if err := c.doJSON(ctx, http.MethodGet, "/v2/guest/approved_lists/"+url.PathEscape(listID), q, nil, &resp, false); err != nil {
			return nil, err
		}
		all = append(all, resp.People...)
		if resp.Cursor == "" || len(resp.People) == 0 {
			break
		}
		cursor = resp.Cursor
	}
	return all, nil
}

func (c *Client) GetGuestDenyList(ctx context.Context, siteID string) (*GuestDenyList, error) {
	q := url.Values{}
	if siteID != "" {
		q.Set("site_id", siteID)
	}
	out := &GuestDenyList{SiteID: siteID}
	cursor := ""
	for page := 0; page < 500; page++ {
		pq := url.Values{}
		for k, vs := range q {
			pq[k] = vs
		}
		if cursor != "" {
			pq.Set("cursor", cursor)
		}
		var resp struct {
			OrgID      string               `json:"org_id"`
			SiteID     string               `json:"site_id"`
			UploadedAt string               `json:"uploaded_at"`
			Cursor     string               `json:"cursor"`
			Items      []GuestDenyListEntry `json:"items"`
		}
		if err := c.doJSON(ctx, http.MethodGet, "/v2/guest/deny_lists", pq, nil, &resp, false); err != nil {
			return nil, err
		}
		if resp.OrgID != "" {
			out.OrgID = resp.OrgID
		}
		if resp.UploadedAt != "" {
			out.UploadedAt = resp.UploadedAt
		}
		out.Entries = append(out.Entries, resp.Items...)
		if resp.Cursor == "" || len(resp.Items) == 0 {
			break
		}
		cursor = resp.Cursor
	}
	return out, nil
}

func (c *Client) UploadGuestDenyList(ctx context.Context, siteID string, entries []GuestDenyListEntry) error {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"first_name", "last_name", "date_of_birth", "notes", "photo_url"}); err != nil {
		return err
	}
	for _, e := range entries {
		if err := w.Write([]string{e.FirstName, e.LastName, e.DateOfBirth, e.Description, ""}); err != nil {
			return err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}
	fields := map[string]string{}
	if siteID != "" {
		fields["site_id"] = siteID
	}
	var resp struct {
		Base64ErrorCSV string `json:"base64_ascii_error_csv"`
	}
	if err := c.doMultipart(ctx, "/v2/guest/deny_lists", fields, "file", "deny_list.csv", buf.Bytes(), &resp); err != nil {
		return err
	}
	if resp.Base64ErrorCSV != "" {
		return fmt.Errorf("deny list upload reported rejected rows (base64_ascii_error_csv=%s)", resp.Base64ErrorCSV)
	}
	return nil
}

func (c *Client) DeleteGuestDenyList(ctx context.Context, siteID string) error {
	q := url.Values{}
	if siteID != "" {
		q.Set("site_id", siteID)
	}
	return c.doJSON(ctx, http.MethodDelete, "/v2/guest/deny_lists", q, nil, nil, false)
}

// ==================== Environment & Viewing Stations ====================

func (c *Client) ListEnvironmentSensors(ctx context.Context) ([]EnvironmentSensor, error) {
	return paginate[EnvironmentSensor](ctx, c, "/v2/environment/sensors", nil)
}

func (c *Client) ListViewingStations(ctx context.Context) ([]ViewingStation, error) {
	return paginate[ViewingStation](ctx, c, "/v2/viewing_stations", nil)
}

// Helpers to ensure JSON encodes [] rather than null.
func nonNilSlice(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func nonNilScheduleEvents(in []AccessScheduleEvent) []AccessScheduleEvent {
	if in == nil {
		return []AccessScheduleEvent{}
	}
	return in
}

func nonNilExceptions(in []DoorException) []DoorException {
	if in == nil {
		return []DoorException{}
	}
	return in
}
