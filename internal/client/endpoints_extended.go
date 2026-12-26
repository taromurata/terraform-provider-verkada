package client

import (
	"context"
	"net/http"
	"net/url"
)

// --- Access Credentials: Cards, License Plates, MFA Codes, QR Codes ---

type AccessCard struct {
	CardID        string `json:"card_id,omitempty"`
	UserID        string `json:"user_id,omitempty"`
	ExternalID    string `json:"external_id,omitempty"`
	Type          string `json:"type"`
	CardNumber    string `json:"card_number,omitempty"`
	FacilityCode  string `json:"facility_code,omitempty"`
	CardNumberHex string `json:"card_number_hex,omitempty"`
	Active        bool   `json:"active"`
}

func (c *Client) AddAccessCard(ctx context.Context, card AccessCard) (*AccessCard, error) {
	var out AccessCard
	if err := c.doJSON(ctx, http.MethodPost, "/v2/access/credentials/cards", nil, card, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteAccessCard(ctx context.Context, cardID, userID, externalID string) error {
	q := url.Values{}
	if userID != "" {
		q.Set("user_id", userID)
	} else if externalID != "" {
		q.Set("external_id", externalID)
	}
	return c.doJSON(ctx, http.MethodDelete, "/v2/access/credentials/cards/"+url.PathEscape(cardID), q, nil, nil, false)
}

type AccessLicensePlate struct {
	LicensePlateNumber string `json:"license_plate_number"`
	Name               string `json:"name,omitempty"`
	Active             bool   `json:"active"`
	UserID             string `json:"user_id,omitempty"`
	ExternalID         string `json:"external_id,omitempty"`
}

func (c *Client) AddAccessLicensePlate(ctx context.Context, lp AccessLicensePlate) (*AccessLicensePlate, error) {
	var out AccessLicensePlate
	if err := c.doJSON(ctx, http.MethodPost, "/v2/access/credentials/license_plates", nil, lp, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateAccessLicensePlate(ctx context.Context, plateNumber, userID, externalID string, active bool) (*AccessLicensePlate, error) {
	body := map[string]any{"active": active}
	if userID != "" {
		body["user_id"] = userID
	} else if externalID != "" {
		body["external_id"] = externalID
	}
	var out AccessLicensePlate
	if err := c.doJSON(ctx, http.MethodPatch, "/v2/access/credentials/license_plates/"+url.PathEscape(plateNumber), nil, body, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteAccessLicensePlate(ctx context.Context, plateNumber, userID, externalID string) error {
	q := url.Values{}
	if userID != "" {
		q.Set("user_id", userID)
	} else if externalID != "" {
		q.Set("external_id", externalID)
	}
	return c.doJSON(ctx, http.MethodDelete, "/v2/access/credentials/license_plates/"+url.PathEscape(plateNumber), q, nil, nil, false)
}

type AccessMFACode struct {
	Code       string `json:"code"`
	UserID     string `json:"user_id,omitempty"`
	ExternalID string `json:"external_id,omitempty"`
}

func (c *Client) AddAccessMFACode(ctx context.Context, mfa AccessMFACode) (*AccessMFACode, error) {
	var out AccessMFACode
	if err := c.doJSON(ctx, http.MethodPost, "/v2/access/credentials/mfa_codes", nil, mfa, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteAccessMFACode(ctx context.Context, code, userID, externalID string) error {
	q := url.Values{}
	if userID != "" {
		q.Set("user_id", userID)
	} else if externalID != "" {
		q.Set("external_id", externalID)
	}
	return c.doJSON(ctx, http.MethodDelete, "/v2/access/credentials/mfa_codes/"+url.PathEscape(code), q, nil, nil, false)
}

type AccessQRCode struct {
	EncodingType    string `json:"encoding_type"`
	QRCode          string `json:"qr_code,omitempty"`
	CardNumber      string `json:"card_number,omitempty"`
	CardNumberHex   string `json:"card_number_hex,omitempty"`
	FacilityCode    string `json:"facility_code,omitempty"`
	Active          bool   `json:"active"`
	ActivationState string `json:"activation_state,omitempty"`
}

func (c *Client) AddAccessQRCode(ctx context.Context, userID string, qr AccessQRCode) (*AccessQRCode, error) {
	var out AccessQRCode
	if err := c.doJSON(ctx, http.MethodPost, "/v2/access/users/"+url.PathEscape(userID)+"/credentials/qr_codes", nil, qr, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateAccessQRCode(ctx context.Context, userID string, qr AccessQRCode) (*AccessQRCode, error) {
	q := qrQueryParams(qr)
	body := map[string]any{"active": qr.Active}
	if qr.ActivationState != "" {
		body["activation_state"] = qr.ActivationState
	}
	var out AccessQRCode
	if err := c.doJSON(ctx, http.MethodPatch, "/v2/access/users/"+url.PathEscape(userID)+"/credentials/qr_codes", q, body, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteAccessQRCode(ctx context.Context, userID string, qr AccessQRCode) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/access/users/"+url.PathEscape(userID)+"/credentials/qr_codes", qrQueryParams(qr), nil, nil, false)
}

func qrQueryParams(qr AccessQRCode) url.Values {
	q := url.Values{}
	q.Set("encoding_type", qr.EncodingType)
	if qr.QRCode != "" {
		q.Set("qr_code", qr.QRCode)
	}
	if qr.CardNumber != "" {
		q.Set("card_number", qr.CardNumber)
	}
	if qr.CardNumberHex != "" {
		q.Set("card_number_hex", qr.CardNumberHex)
	}
	if qr.FacilityCode != "" {
		q.Set("facility_code", qr.FacilityCode)
	}
	return q
}

// --- Access Schedule Event (standalone) ---

func (c *Client) GetAccessScheduleEvent(ctx context.Context, levelID, eventID string) (*AccessScheduleEvent, error) {
	var out AccessScheduleEvent
	if err := c.doJSON(ctx, http.MethodGet, "/v2/access/access_levels/"+url.PathEscape(levelID)+"/access_schedule_events/"+url.PathEscape(eventID), nil, nil, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateAccessScheduleEvent(ctx context.Context, levelID, eventID string, ev AccessScheduleEvent) (*AccessScheduleEvent, error) {
	payload := map[string]any{
		"start_time":      ev.StartTime,
		"end_time":        ev.EndTime,
		"recurrence_rule": ev.RecurrenceRule,
	}
	if ev.DoorStatus != "" {
		payload["door_status"] = ev.DoorStatus
	}
	var out AccessScheduleEvent
	if err := c.doJSON(ctx, http.MethodPatch, "/v2/access/access_levels/"+url.PathEscape(levelID)+"/access_schedule_events/"+url.PathEscape(eventID), nil, payload, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

// --- Exception Calendar individual Exception ---

func (c *Client) CreateCalendarException(ctx context.Context, calendarID string, ex DoorException) (*DoorException, error) {
	var out struct {
		DoorException
		DoorExceptionID string `json:"door_exception_id"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/v2/access/exception_calendars/"+url.PathEscape(calendarID)+"/exceptions", nil, ex, &out, false); err != nil {
		return nil, err
	}
	if out.ExceptionID == "" && out.DoorExceptionID != "" {
		out.ExceptionID = out.DoorExceptionID
	}
	return &out.DoorException, nil
}

func (c *Client) GetCalendarException(ctx context.Context, calendarID, exceptionID string) (*DoorException, error) {
	var out struct {
		DoorException
		DoorExceptionID string `json:"door_exception_id"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/v2/access/exception_calendars/"+url.PathEscape(calendarID)+"/exceptions/"+url.PathEscape(exceptionID), nil, nil, &out, false); err != nil {
		return nil, err
	}
	if out.ExceptionID == "" && out.DoorExceptionID != "" {
		out.ExceptionID = out.DoorExceptionID
	}
	return &out.DoorException, nil
}

func (c *Client) UpdateCalendarException(ctx context.Context, calendarID, exceptionID string, ex DoorException) (*DoorException, error) {
	var out struct {
		DoorException
		DoorExceptionID string `json:"door_exception_id"`
	}
	if err := c.doJSON(ctx, http.MethodPut, "/v2/access/exception_calendars/"+url.PathEscape(calendarID)+"/exceptions/"+url.PathEscape(exceptionID), nil, ex, &out, false); err != nil {
		return nil, err
	}
	if out.ExceptionID == "" && out.DoorExceptionID != "" {
		out.ExceptionID = out.DoorExceptionID
	}
	return &out.DoorException, nil
}

func (c *Client) DeleteCalendarException(ctx context.Context, calendarID, exceptionID string) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/access/exception_calendars/"+url.PathEscape(calendarID)+"/exceptions/"+url.PathEscape(exceptionID), nil, nil, nil, false)
}

// --- Access Scenario State ---

func (c *Client) ActivateAccessScenario(ctx context.Context, scenarioID string) error {
	return c.doJSON(ctx, http.MethodPost, "/v2/access/scenarios/"+url.PathEscape(scenarioID)+"/activate", nil, nil, nil, false)
}

func (c *Client) ReleaseAccessScenario(ctx context.Context, scenarioID string) error {
	return c.doJSON(ctx, http.MethodPost, "/v2/access/scenarios/"+url.PathEscape(scenarioID)+"/release", nil, nil, nil, false)
}

// --- Persons of Interest ---

func (c *Client) CreatePersonOfInterest(ctx context.Context, label, base64Image string) (*PersonOfInterest, error) {
	var out PersonOfInterest
	if err := c.doJSON(ctx, http.MethodPost, "/v2/cameras/people/persons_of_interest", nil, map[string]string{
		"label":        label,
		"base64_image": base64Image,
	}, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdatePersonOfInterest(ctx context.Context, personID, label string) (*PersonOfInterest, error) {
	var out PersonOfInterest
	if err := c.doJSON(ctx, http.MethodPatch, "/v2/cameras/people/persons_of_interest/"+url.PathEscape(personID), nil, map[string]string{
		"label": label,
	}, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeletePersonOfInterest(ctx context.Context, personID string) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/cameras/people/persons_of_interest/"+url.PathEscape(personID), nil, nil, nil, false)
}

// --- Helix Events ---

type HelixEvent struct {
	EventID      string         `json:"event_id,omitempty"`
	EventTypeUID string         `json:"event_type_uid"`
	CameraID     string         `json:"camera_id"`
	OccurredAt   string         `json:"occurred_at"`
	Flagged      bool           `json:"flagged"`
	Attributes   map[string]any `json:"attributes,omitempty"`
}

func (c *Client) CreateHelixEvent(ctx context.Context, ev HelixEvent) (*HelixEvent, error) {
	var out HelixEvent
	if err := c.doJSON(ctx, http.MethodPost, "/v2/cameras/helix/events", nil, ev, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetHelixEvent(ctx context.Context, eventID string) (*HelixEvent, error) {
	var out HelixEvent
	if err := c.doJSON(ctx, http.MethodGet, "/v2/cameras/helix/events/"+url.PathEscape(eventID), nil, nil, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateHelixEvent(ctx context.Context, eventID string, flagged bool, attrs map[string]any) (*HelixEvent, error) {
	var out HelixEvent
	if err := c.doJSON(ctx, http.MethodPatch, "/v2/cameras/helix/events/"+url.PathEscape(eventID), nil, map[string]any{
		"flagged":    flagged,
		"attributes": attrs,
	}, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteHelixEvent(ctx context.Context, eventID string) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/cameras/helix/events/"+url.PathEscape(eventID), nil, nil, nil, false)
}

// --- Guest Approved List Members & Guest Events ---

type GuestApprovedPersonRequest struct {
	ApprovedListIDs     []string `json:"approved_list_ids"`
	FullName            string   `json:"full_name"`
	Email               string   `json:"email"`
	ExternalID          string   `json:"external_id,omitempty"`
	PhoneNumber         string   `json:"phone_number,omitempty"`
	Address             string   `json:"address,omitempty"`
	DateOfBirth         string   `json:"date_of_birth,omitempty"`
	ExpirationTimestamp string   `json:"expiration_timestamp,omitempty"`
}

func (c *Client) AddPeopleToApprovedLists(ctx context.Context, people []GuestApprovedPersonRequest) error {
	return c.doJSON(ctx, http.MethodPatch, "/v2/guest/approved_lists/add", nil, map[string]any{"people": people}, nil, false)
}

func (c *Client) RemovePeopleFromApprovedLists(ctx context.Context, personID, externalID string, listIDs []string) error {
	item := map[string]any{}
	if personID != "" {
		item["person_id"] = personID
	}
	if externalID != "" {
		item["external_id"] = externalID
	}
	if len(listIDs) > 0 {
		item["approved_list_ids"] = listIDs
	}
	return c.doJSON(ctx, http.MethodPatch, "/v2/guest/approved_lists/remove", nil, map[string]any{"people": []any{item}}, nil, false)
}

type GuestEventTime struct {
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type GuestEventInvitee struct {
	FullName    string `json:"full_name"`
	Email       string `json:"email,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

type GuestEventCreateRequest struct {
	SiteID           string              `json:"site_id"`
	HostID           string              `json:"host_id"`
	GuestTypeID      string              `json:"guest_type_id"`
	EventName        string              `json:"event_name,omitempty"`
	EventDescription string              `json:"event_description,omitempty"`
	EventAddress     string              `json:"event_address,omitempty"`
	EventTimes       []GuestEventTime    `json:"event_times"`
	Invitees         []GuestEventInvitee `json:"invitees,omitempty"`
	RSVPEnabled      bool                `json:"rsvp_enabled"`
	WalkInEnabled    bool                `json:"walk_in_enabled"`
}

type GuestEventDetail struct {
	GuestEventID     string `json:"guest_event_id"`
	SiteID           string `json:"site_id"`
	HostID           string `json:"host_id"`
	GuestTypeID      string `json:"guest_type_id,omitempty"`
	EventName        string `json:"event_name,omitempty"`
	EventDescription string `json:"event_description,omitempty"`
	EventAddress     string `json:"event_address,omitempty"`
	StartTime        string `json:"start_time"`
	EndTime          string `json:"end_time"`
	Status           string `json:"status"`
	RSVPLink         string `json:"rsvp_link,omitempty"`
	WalkInEnabled    bool   `json:"walk_in_enabled"`
}

func (c *Client) CreateGuestEvent(ctx context.Context, req GuestEventCreateRequest) (*GuestEventDetail, error) {
	var out GuestEventDetail
	if err := c.doJSON(ctx, http.MethodPost, "/v2/guest/guest_events", nil, req, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetGuestEvent(ctx context.Context, eventID string) (*GuestEventDetail, error) {
	var out GuestEventDetail
	if err := c.doJSON(ctx, http.MethodGet, "/v2/guest/guest_events/"+url.PathEscape(eventID), nil, nil, &out, false); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteGuestEvent(ctx context.Context, eventID string) error {
	return c.doJSON(ctx, http.MethodDelete, "/v2/guest/guest_events/"+url.PathEscape(eventID), nil, nil, nil, false)
}
