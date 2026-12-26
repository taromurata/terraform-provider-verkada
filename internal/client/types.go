package client

// RegionBaseURL maps a Verkada service region code to its API base URL.
func RegionBaseURL(region string) string {
	switch region {
	case "", "us", "api":
		return "https://api.verkada.com"
	case "us-oh", "oh", "api.oh":
		return "https://api.oh.verkada.com"
	case "eu", "api.eu":
		return "https://api.eu.verkada.com"
	case "au", "api.au":
		return "https://api.au.verkada.com"
	case "gov", "us-gov":
		return "https://api.verkadagov.com"
	default:
		return "https://api.verkada.com"
	}
}

// --- Core Users ---

type CoreUser struct {
	UserID        string `json:"user_id,omitempty"`
	ExternalID    string `json:"external_id,omitempty"`
	Active        bool   `json:"active,omitempty"`
	Email         string `json:"email,omitempty"`
	FirstName     string `json:"first_name,omitempty"`
	MiddleName    string `json:"middle_name,omitempty"`
	LastName      string `json:"last_name,omitempty"`
	Phone         string `json:"phone,omitempty"`
	CompanyName   string `json:"company_name,omitempty"`
	Department    string `json:"department,omitempty"`
	DepartmentID  string `json:"department_id,omitempty"`
	EmployeeID    string `json:"employee_id,omitempty"`
	EmployeeTitle string `json:"employee_title,omitempty"`
	EmployeeType  string `json:"employee_type,omitempty"`
}

type CreateUserRequest struct {
	ExternalID    string `json:"external_id,omitempty"`
	Email         string `json:"email,omitempty"`
	FirstName     string `json:"first_name,omitempty"`
	MiddleName    string `json:"middle_name,omitempty"`
	LastName      string `json:"last_name,omitempty"`
	Phone         string `json:"phone,omitempty"`
	CompanyName   string `json:"company_name,omitempty"`
	Department    string `json:"department,omitempty"`
	DepartmentID  string `json:"department_id,omitempty"`
	EmployeeID    string `json:"employee_id,omitempty"`
	EmployeeTitle string `json:"employee_title,omitempty"`
	EmployeeType  string `json:"employee_type,omitempty"`
}

// --- Access Users ---

type AccessUserListItem struct {
	UserID                  string `json:"user_id"`
	ExternalID              string `json:"external_id,omitempty"`
	FullName                string `json:"full_name,omitempty"`
	Email                   string `json:"email,omitempty"`
	CompanyName             string `json:"company_name,omitempty"`
	Department              string `json:"department,omitempty"`
	DepartmentID            string `json:"department_id,omitempty"`
	EmployeeID              string `json:"employee_id,omitempty"`
	EmployeeTitle           string `json:"employee_title,omitempty"`
	HasProfilePhoto         bool   `json:"has_profile_photo,omitempty"`
	IsVisitor               bool   `json:"is_visitor,omitempty"`
	ProfilePhotoLastUpdated string `json:"profile_photo_last_updated,omitempty"`
}

type AccessUserDetail struct {
	UserID                  string `json:"user_id"`
	ExternalID              string `json:"external_id,omitempty"`
	StartDate               string `json:"start_date,omitempty"`
	EndDate                 string `json:"end_date,omitempty"`
	BLEUnlock               bool   `json:"ble_unlock"`
	RemoteUnlock            bool   `json:"remote_unlock"`
	EntryCode               string `json:"entry_code,omitempty"`
	HasProfilePhoto         bool   `json:"has_profile_photo,omitempty"`
	ProfilePhotoLastUpdated string `json:"profile_photo_last_updated,omitempty"`
}

// --- Access Groups ---

type AccessGroupItem struct {
	GroupID string `json:"group_id"`
	Name    string `json:"name"`
}

type AccessGroup struct {
	GroupID string   `json:"group_id"`
	Name    string   `json:"name"`
	UserIDs []string `json:"user_ids"`
}

// --- Access Levels ---

type AccessScheduleRecurrenceRule struct {
	Frequency string   `json:"frequency"` // e.g. "weekly"
	Interval  int      `json:"interval"`  // e.g. 1
	ByDay     []string `json:"by_day"`    // e.g. ["Monday"]
}

type AccessScheduleEvent struct {
	AccessScheduleEventID string                       `json:"access_schedule_event_id,omitempty"`
	DoorStatus            string                       `json:"door_status,omitempty"` // default "access_granted"
	StartTime             string                       `json:"start_time"`            // HH:MM
	EndTime               string                       `json:"end_time"`              // HH:MM
	RecurrenceRule        AccessScheduleRecurrenceRule `json:"recurrence_rule"`
}

type AccessLevel struct {
	AccessLevelID        string                `json:"access_level_id,omitempty"`
	Name                 string                `json:"name"`
	Sites                []string              `json:"sites"`
	Doors                []string              `json:"doors"`
	AccessGroups         []string              `json:"access_groups"`
	AccessScheduleEvents []AccessScheduleEvent `json:"access_schedule_events"`
	LastUpdatedAt        string                `json:"last_updated_at,omitempty"`
}

// --- Access Exception Calendars ---

type ExceptionRecurrenceRule struct {
	Frequency     string   `json:"frequency"`
	Interval      int      `json:"interval"`
	ByDay         []string `json:"by_day,omitempty"`
	ByMonth       *int     `json:"by_month,omitempty"`
	ByMonthDay    *int     `json:"by_month_day,omitempty"`
	BySetPos      *int     `json:"by_set_pos,omitempty"`
	Count         *int     `json:"count,omitempty"`
	Until         string   `json:"until,omitempty"`
	ExcludedDates []string `json:"excluded_dates,omitempty"`
}

type DoorException struct {
	ExceptionID          string                   `json:"exception_id,omitempty"`
	CalendarID           string                   `json:"calendar_id,omitempty"`
	Date                 string                   `json:"date"`
	DoorStatus           string                   `json:"door_status"`
	AllDayDefault        bool                     `json:"all_day_default"`
	StartTime            string                   `json:"start_time,omitempty"`
	EndTime              string                   `json:"end_time,omitempty"`
	DoubleBadge          bool                     `json:"double_badge"`
	DoubleBadgeGroupIDs  []string                 `json:"double_badge_group_ids,omitempty"`
	FirstPersonIn        bool                     `json:"first_person_in"`
	FirstPersonInGroupID []string                 `json:"first_person_in_group_ids,omitempty"`
	RecurrenceRule       *ExceptionRecurrenceRule `json:"recurrence_rule,omitempty"`
}

type ExceptionCalendar struct {
	CalendarID    string          `json:"calendar_id,omitempty"`
	Name          string          `json:"name"`
	Doors         []string        `json:"doors"`
	Exceptions    []DoorException `json:"exceptions"`
	LastUpdatedAt string          `json:"last_updated_at,omitempty"`
}

// --- Access Doors & Scenarios (Read-Only) ---

type DoorCameraInfo struct {
	InsideCameraID   string `json:"inside_camera_id,omitempty"`
	OutsideCameraID  string `json:"outside_camera_id,omitempty"`
	IntercomCameraID string `json:"intercom_camera_id,omitempty"`
}

type SiteRef struct {
	SiteID string `json:"site_id"`
	Name   string `json:"name"`
}

type AccessDoor struct {
	DoorID            string          `json:"door_id"`
	Name              string          `json:"name"`
	ACUID             string          `json:"acu_id,omitempty"`
	ACUName           string          `json:"acu_name,omitempty"`
	APIControlEnabled bool            `json:"api_control_enabled"`
	Timezone          string          `json:"timezone,omitempty"`
	Site              *SiteRef        `json:"site,omitempty"`
	CameraInfo        *DoorCameraInfo `json:"camera_info,omitempty"`
}

type ScenarioDoorConfig struct {
	DoorID        string `json:"door_id"`
	DoorLockState string `json:"door_lock_state"`
}

type AccessScenario struct {
	ScenarioID                 string               `json:"scenario_id"`
	Name                       string               `json:"name"`
	ScenarioType               string               `json:"scenario_type"`
	State                      string               `json:"state"`
	ScenarioColor              string               `json:"scenario_color,omitempty"`
	ScenarioMessage            string               `json:"scenario_message,omitempty"`
	Message                    string               `json:"message,omitempty"`
	SiteCount                  int                  `json:"site_count"`
	Sites                      []string             `json:"sites,omitempty"`
	DoorsToLock                []string             `json:"doors_to_lock,omitempty"`
	DoorConfigurations         []ScenarioDoorConfig `json:"door_configurations,omitempty"`
	UserGroupsWithDoorAccess   []string             `json:"user_groups_with_door_access,omitempty"`
	UserGroupsWithEnableAccess []string             `json:"user_groups_with_enable_access,omitempty"`
	UserGroupsWithDisable      []string             `json:"user_groups_with_disable_access,omitempty"`
}

// --- Helix Event Types ---

type HelixEventType struct {
	EventTypeUID string            `json:"event_type_uid,omitempty"`
	Name         string            `json:"name"`
	EventSchema  map[string]string `json:"event_schema"`
}

// --- Cameras, LPR, People, Cloud Backup, Audio, MQTT ---

type CameraSite struct {
	SiteID       string `json:"site_id"`
	Name         string `json:"name"`
	ParentSiteID string `json:"parent_site_id,omitempty"`
	Path         string `json:"path"`
}

type FirmwareUpdateWindow struct {
	Days                     []string `json:"days"`
	StartSecondsFromMidnight int      `json:"start_seconds_from_midnight"`
	EndSecondsFromMidnight   int      `json:"end_seconds_from_midnight"`
}

type Camera struct {
	CameraID              string                 `json:"camera_id"`
	Name                  string                 `json:"name"`
	Model                 string                 `json:"model,omitempty"`
	Serial                string                 `json:"serial,omitempty"`
	MAC                   string                 `json:"mac,omitempty"`
	LocalIP               string                 `json:"local_ip,omitempty"`
	Status                string                 `json:"status,omitempty"`
	Firmware              string                 `json:"firmware,omitempty"`
	SiteID                string                 `json:"site_id,omitempty"`
	SiteName              string                 `json:"site_name,omitempty"`
	Location              string                 `json:"location,omitempty"`
	LocationLat           float64                `json:"location_lat,omitempty"`
	LocationLon           float64                `json:"location_lon,omitempty"`
	LocationAngle         float64                `json:"location_angle,omitempty"`
	Timezone              string                 `json:"timezone,omitempty"`
	DateAdded             string                 `json:"date_added,omitempty"`
	LastOnline            string                 `json:"last_online,omitempty"`
	DeviceRetentionDays   int                    `json:"device_retention_days,omitempty"`
	CloudRetentionDays    int                    `json:"cloud_retention_days,omitempty"`
	PeopleHistoryEnabled  bool                   `json:"people_history_enabled,omitempty"`
	VehicleHistoryEnabled bool                   `json:"vehicle_history_enabled,omitempty"`
	FirmwareUpdateSched   []FirmwareUpdateWindow `json:"firmware_update_schedule,omitempty"`
}

type CloudBackupWindow struct {
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type CloudBackupSettings struct {
	CameraID                         string            `json:"camera_id,omitempty"`
	Enabled                          bool              `json:"enabled"`
	BackupDays                       []string          `json:"backup_days"`
	BackupWindow                     CloudBackupWindow `json:"backup_window"`
	UploadWindow                     CloudBackupWindow `json:"upload_window"`
	VideoQuality                     string            `json:"video_quality"`
	VideoToUpload                    string            `json:"video_to_upload"`
	LatestHighQualitySegmentTime     string            `json:"latest_high_quality_segment_time,omitempty"`
	LatestStandardQualitySegmentTime string            `json:"latest_standard_quality_segment_time,omitempty"`
}

type CameraAudioStatus struct {
	CameraID string `json:"camera_id"`
	Enabled  bool   `json:"enabled"`
}

type CameraMQTTConfig struct {
	CameraID       string `json:"camera_id,omitempty"`
	BrokerHostPort string `json:"broker_host_port"`
	BrokerCert     string `json:"broker_cert"`
	ClientUsername string `json:"client_username,omitempty"`
	ClientPassword string `json:"client_password,omitempty"`
}

type PTZPreset struct {
	PresetID  string `json:"preset_id"`
	Position  int    `json:"position"`
	IsHome    bool   `json:"is_home"`
	CreatedAt string `json:"created_at,omitempty"`
}

type OccupancyTrendsLinePoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type OccupancyTrendsLine struct {
	Direction string                   `json:"direction"`
	Start     OccupancyTrendsLinePoint `json:"start"`
	End       OccupancyTrendsLinePoint `json:"end"`
}

type OccupancyTrendsLinePreset struct {
	PresetID    string                `json:"preset_id"`
	ObjectClass string                `json:"object_class"`
	Lines       []OccupancyTrendsLine `json:"lines"`
}

type OccupancyTrendsCameraLines struct {
	CameraID string                      `json:"camera_id"`
	Presets  []OccupancyTrendsLinePreset `json:"presets"`
}

type OperationalDashboardWidget struct {
	WidgetID   string `json:"widget_id"`
	WidgetName string `json:"widget_name"`
	WidgetType string `json:"widget_type"`
}

type OperationalDashboard struct {
	DashboardID   string                       `json:"dashboard_id"`
	DashboardName string                       `json:"dashboard_name"`
	CreatedAt     string                       `json:"created_at"`
	Timezone      string                       `json:"timezone"`
	SiteIDs       []string                     `json:"site_ids,omitempty"`
	Widgets       []OperationalDashboardWidget `json:"widgets,omitempty"`
}

type LicensePlateOfInterest struct {
	LicensePlate string `json:"license_plate"`
	Description  string `json:"description"`
	CreatedAt    string `json:"created_at,omitempty"`
}

type LPRZone struct {
	ZoneID          string `json:"zone_id"`
	ZoneName        string `json:"zone_name"`
	PreviewCameraID string `json:"preview_camera_id"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type PersonOfInterest struct {
	PersonID   string `json:"person_id"`
	Label      string `json:"label"`
	CreatedAt  string `json:"created_at,omitempty"`
	LastSeenAt string `json:"last_seen_at,omitempty"`
}

type PeopleList struct {
	ListID             string `json:"list_id"`
	Name               string `json:"name"`
	IsPublic           bool   `json:"is_public"`
	SystemListCategory string `json:"system_list_category,omitempty"`
}

type SmartList struct {
	ListID               string   `json:"list_id"`
	Name                 string   `json:"name"`
	IsPublic             bool     `json:"is_public"`
	OnboardingComplete   bool     `json:"onboarding_complete"`
	CameraIDs            []string `json:"camera_ids,omitempty"`
	AllowedPeopleListIDs []string `json:"allowed_people_list_ids,omitempty"`
}

// --- Guest ---

type GuestSite struct {
	SiteID   string `json:"site_id"`
	SiteName string `json:"site_name"`
	OrgID    string `json:"org_id"`
}

type GuestType struct {
	GuestTypeID       string `json:"guest_type_id"`
	Name              string `json:"name"`
	EnabledForInvites bool   `json:"enabled_for_invites"`
	SiteID            string `json:"site_id,omitempty"`
}

type GuestHost struct {
	HostID               string `json:"host_id"`
	FirstName            string `json:"first_name"`
	LastName             string `json:"last_name"`
	FullName             string `json:"full_name"`
	Email                string `json:"email,omitempty"`
	PhoneNumber          string `json:"phone_number,omitempty"`
	HasDelegate          bool   `json:"has_delegate"`
	RequiresHostApproval bool   `json:"requires_host_approval"`
	SiteID               string `json:"site_id,omitempty"`
}

type GuestApprovedList struct {
	ApprovedListID string                    `json:"approved_list_id"`
	Name           string                    `json:"name"`
	SiteID         string                    `json:"site_id"`
	Members        []GuestApprovedListMember `json:"members,omitempty"`
}

type GuestApprovedListMember struct {
	PersonID            string `json:"person_id"`
	ExternalID          string `json:"external_id,omitempty"`
	FullName            string `json:"full_name"`
	Email               string `json:"email"`
	PhoneNumber         string `json:"phone_number,omitempty"`
	Address             string `json:"address,omitempty"`
	DateOfBirth         string `json:"date_of_birth,omitempty"`
	ExpirationTimestamp string `json:"expiration_timestamp,omitempty"`
}

type GuestDenyListEntry struct {
	DenyListEntryID string `json:"deny_list_entry_id,omitempty"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	DateOfBirth     string `json:"date_of_birth,omitempty"`
	Description     string `json:"description,omitempty"`
	PresignedURL    string `json:"presigned_url,omitempty"`
}

type GuestDenyList struct {
	OrgID      string               `json:"org_id,omitempty"`
	SiteID     string               `json:"site_id,omitempty"`
	UploadedAt string               `json:"uploaded_at,omitempty"`
	Entries    []GuestDenyListEntry `json:"entries"`
}

// --- Environment Sensors & Viewing Stations ---

type EnvironmentSensor struct {
	DeviceID     string   `json:"device_id"`
	DeviceName   string   `json:"device_name,omitempty"`
	DeviceSerial string   `json:"device_serial,omitempty"`
	Model        string   `json:"model,omitempty"`
	IsOnline     bool     `json:"is_online"`
	Timezone     string   `json:"timezone,omitempty"`
	Readings     []string `json:"readings,omitempty"`
}

type ViewingStation struct {
	DeviceID            string  `json:"device_id"`
	Name                string  `json:"name,omitempty"`
	ClaimedSerialNumber string  `json:"claimed_serial_number"`
	LastStatus          string  `json:"last_status"`
	AppVersion          string  `json:"app_version,omitempty"`
	IPAddress           string  `json:"ip_address,omitempty"`
	LastSeenAt          string  `json:"last_seen_at,omitempty"`
	Location            string  `json:"location,omitempty"`
	LocationLat         float64 `json:"location_lat,omitempty"`
	LocationLon         float64 `json:"location_lon,omitempty"`
	SiteID              string  `json:"site_id,omitempty"`
	Timezone            string  `json:"timezone,omitempty"`
}
