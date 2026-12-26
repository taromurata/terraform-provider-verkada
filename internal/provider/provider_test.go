package provider_test

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	client "github.com/taromurata/terraform-provider-verkada/internal/client"
)

type testMockAPI struct {
	mu           sync.Mutex
	seq          atomic.Uint64
	users        map[string]*client.CoreUser
	accUsers     map[string]*client.AccessUserDetail
	cards        map[string]*client.AccessCard
	plates       map[string]*client.AccessLicensePlate
	mfas         map[string]*client.AccessMFACode
	qrs          map[string]*client.AccessQRCode
	groups       map[string]*client.AccessGroup
	levels       map[string]*client.AccessLevel
	cals         map[string]*client.ExceptionCalendar
	helix        map[string]*client.HelixEventType
	helixEvents  map[string]*client.HelixEvent
	lpr          map[string]*client.LicensePlateOfInterest
	pois         map[string]*client.PersonOfInterest
	backups      map[string]*client.CloudBackupSettings
	audio        map[string]*client.CameraAudioStatus
	mqtt         map[string]*client.CameraMQTTConfig
	deny         map[string]*client.GuestDenyList
	scenarioStat map[string]string
	futurePols   map[string]map[string]any // simulates a brand-new Verkada API endpoint!
}

func newTestMockAPI() *testMockAPI {
	return &testMockAPI{
		users:        map[string]*client.CoreUser{},
		accUsers:     map[string]*client.AccessUserDetail{},
		cards:        map[string]*client.AccessCard{},
		plates:       map[string]*client.AccessLicensePlate{},
		mfas:         map[string]*client.AccessMFACode{},
		qrs:          map[string]*client.AccessQRCode{},
		groups:       map[string]*client.AccessGroup{},
		levels:       map[string]*client.AccessLevel{},
		cals:         map[string]*client.ExceptionCalendar{},
		helix:        map[string]*client.HelixEventType{},
		helixEvents:  map[string]*client.HelixEvent{},
		lpr:          map[string]*client.LicensePlateOfInterest{},
		pois:         map[string]*client.PersonOfInterest{},
		backups:      map[string]*client.CloudBackupSettings{},
		audio:        map[string]*client.CameraAudioStatus{},
		mqtt:         map[string]*client.CameraMQTTConfig{},
		deny:         map[string]*client.GuestDenyList{},
		scenarioStat: map[string]string{"scn-1": "inactive"},
		futurePols:   map[string]map[string]any{},
	}
}

func (m *testMockAPI) id(prefix string) string {
	return fmt.Sprintf("%s-%04d", prefix, m.seq.Add(1))
}

func (m *testMockAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/token" && r.Method == http.MethodPost {
		writeJSON(w, http.StatusOK, map[string]string{"token": "test-tok"})
		return
	}
	if r.Header.Get("x-verkada-auth") != "test-tok" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error_code": "unauthorized", "message": "bad token"})
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	p := r.URL.Path

	switch {
	// --- Hypothetical future Verkada API endpoint (tests Day-0 verkada_api_resource + verkada_api_request pagination) ---
	case p == "/v2/future_feature/policies":
		if r.Method == http.MethodPost {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			pid := m.id("pol")
			body["policy_id"] = pid
			body["status"] = "active"
			m.futurePols[pid] = body
			writeJSON(w, http.StatusCreated, body)
			return
		}
		if r.Method == http.MethodGet {
			// Two-page cursor pagination test!
			cur := r.URL.Query().Get("cursor")
			if cur == "" {
				writeJSON(w, http.StatusOK, map[string]any{
					"items":  []map[string]any{{"id": "page1-item"}},
					"cursor": "page2",
				})
			} else {
				writeJSON(w, http.StatusOK, map[string]any{
					"items":  []map[string]any{{"id": "page2-item"}},
					"cursor": "",
				})
			}
			return
		}
	case strings.HasPrefix(p, "/v2/future_feature/policies/"):
		pid := strings.TrimPrefix(p, "/v2/future_feature/policies/")
		pol, ok := m.futurePols[pid]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, pol)
		case http.MethodPatch:
			var patch map[string]any
			_ = json.NewDecoder(r.Body).Decode(&patch)
			for k, v := range patch {
				pol[k] = v
			}
			writeJSON(w, http.StatusOK, pol)
		case http.MethodDelete:
			delete(m.futurePols, pid)
			w.WriteHeader(http.StatusNoContent)
		}

	// --- Core Users ---
	case p == "/v2/core/users":
		switch r.Method {
		case http.MethodPost:
			var req client.CreateUserRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			id := m.id("usr")
			u := &client.CoreUser{UserID: id, Active: true, Email: req.Email, FirstName: req.FirstName, LastName: req.LastName, Department: req.Department}
			m.users[id] = u
			m.accUsers[id] = &client.AccessUserDetail{UserID: id}
			writeJSON(w, http.StatusCreated, u)
		case http.MethodGet:
			u, ok := m.users[r.URL.Query().Get("user_id")]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, u)
		case http.MethodPatch:
			u, ok := m.users[r.URL.Query().Get("user_id")]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			var patch map[string]string
			_ = json.NewDecoder(r.Body).Decode(&patch)
			if v, ok := patch["department"]; ok {
				u.Department = v
			}
			writeJSON(w, http.StatusOK, u)
		case http.MethodDelete:
			uid := r.URL.Query().Get("user_id")
			delete(m.users, uid)
			delete(m.accUsers, uid)
			w.WriteHeader(http.StatusNoContent)
		}

	// --- Access Credentials ---
	case p == "/v2/access/credentials/cards" && r.Method == http.MethodPost:
		var c client.AccessCard
		_ = json.NewDecoder(r.Body).Decode(&c)
		c.CardID = m.id("card")
		m.cards[c.CardID] = &c
		writeJSON(w, http.StatusCreated, c)
	case strings.HasPrefix(p, "/v2/access/credentials/cards/") && r.Method == http.MethodDelete:
		delete(m.cards, strings.TrimPrefix(p, "/v2/access/credentials/cards/"))
		w.WriteHeader(http.StatusNoContent)
	case p == "/v2/access/credentials/license_plates" && r.Method == http.MethodPost:
		var lp client.AccessLicensePlate
		_ = json.NewDecoder(r.Body).Decode(&lp)
		m.plates[lp.LicensePlateNumber] = &lp
		writeJSON(w, http.StatusCreated, lp)
	case strings.HasPrefix(p, "/v2/access/credentials/license_plates/"):
		pl := strings.TrimPrefix(p, "/v2/access/credentials/license_plates/")
		if r.Method == http.MethodDelete {
			delete(m.plates, pl)
			w.WriteHeader(http.StatusNoContent)
		} else if r.Method == http.MethodPatch {
			var b struct {
				Active bool `json:"active"`
			}
			_ = json.NewDecoder(r.Body).Decode(&b)
			if lp, ok := m.plates[pl]; ok {
				lp.Active = b.Active
				writeJSON(w, http.StatusOK, lp)
			}
		}
	case p == "/v2/access/credentials/mfa_codes" && r.Method == http.MethodPost:
		var mc client.AccessMFACode
		_ = json.NewDecoder(r.Body).Decode(&mc)
		m.mfas[mc.Code] = &mc
		writeJSON(w, http.StatusCreated, mc)
	case strings.HasPrefix(p, "/v2/access/credentials/mfa_codes/") && r.Method == http.MethodDelete:
		delete(m.mfas, strings.TrimPrefix(p, "/v2/access/credentials/mfa_codes/"))
		w.WriteHeader(http.StatusNoContent)

	// --- Access Users & QR Codes ---
	case strings.HasPrefix(p, "/v2/access/users/"):
		parts := strings.Split(strings.TrimPrefix(p, "/v2/access/users/"), "/")
		uid, _ := url.PathUnescape(parts[0])
		au, ok := m.accUsers[uid]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if len(parts) == 1 && r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, au)
			return
		}
		if len(parts) == 2 && parts[1] == "ble" {
			var b struct {
				Active bool `json:"active"`
			}
			_ = json.NewDecoder(r.Body).Decode(&b)
			au.BLEUnlock = b.Active
			writeJSON(w, http.StatusOK, map[string]any{"user_id": uid, "ble_unlock": au.BLEUnlock})
			return
		}
		if len(parts) == 2 && parts[1] == "entry_code" {
			if r.Method == http.MethodDelete {
				au.EntryCode = ""
				w.WriteHeader(http.StatusNoContent)
				return
			}
			var b struct {
				EntryCode string `json:"entry_code"`
			}
			_ = json.NewDecoder(r.Body).Decode(&b)
			au.EntryCode = b.EntryCode
			writeJSON(w, http.StatusOK, map[string]any{"user_id": uid})
			return
		}
		if len(parts) == 3 && parts[1] == "credentials" && parts[2] == "qr_codes" {
			if r.Method == http.MethodPost {
				var qr client.AccessQRCode
				_ = json.NewDecoder(r.Body).Decode(&qr)
				m.qrs[uid] = &qr
				writeJSON(w, http.StatusCreated, qr)
			} else if r.Method == http.MethodDelete {
				delete(m.qrs, uid)
				w.WriteHeader(http.StatusNoContent)
			}
		}

	// --- Access Groups ---
	case p == "/v2/access/access_groups":
		if r.Method == http.MethodGet {
			items := make([]client.AccessGroupItem, 0, len(m.groups))
			for _, g := range m.groups {
				items = append(items, client.AccessGroupItem{GroupID: g.GroupID, Name: g.Name})
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items, "cursor": ""})
			return
		}
		if r.Method == http.MethodPost {
			var b struct {
				Name string `json:"name"`
			}
			_ = json.NewDecoder(r.Body).Decode(&b)
			id := m.id("grp")
			g := &client.AccessGroup{GroupID: id, Name: b.Name, UserIDs: []string{}}
			m.groups[id] = g
			writeJSON(w, http.StatusCreated, g)
		}
	case strings.HasPrefix(p, "/v2/access/access_groups/"):
		parts := strings.Split(strings.TrimPrefix(p, "/v2/access/access_groups/"), "/")
		gid := parts[0]
		g, ok := m.groups[gid]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if len(parts) == 1 {
			if r.Method == http.MethodGet {
				writeJSON(w, http.StatusOK, g)
			} else if r.Method == http.MethodDelete {
				delete(m.groups, gid)
				w.WriteHeader(http.StatusNoContent)
			}
			return
		}
		if parts[1] == "users" && r.Method == http.MethodPost {
			var b struct {
				UserIDs []string `json:"user_ids"`
			}
			_ = json.NewDecoder(r.Body).Decode(&b)
			sort.Strings(b.UserIDs)
			g.UserIDs = b.UserIDs
			writeJSON(w, http.StatusOK, g)
		}

	// --- Access Levels & Scenarios ---
	case p == "/v2/access/access_levels" && r.Method == http.MethodPost:
		var lv client.AccessLevel
		_ = json.NewDecoder(r.Body).Decode(&lv)
		lv.AccessLevelID = m.id("al")
		lv.LastUpdatedAt = time.Now().UTC().Format(time.RFC3339)
		m.levels[lv.AccessLevelID] = &lv
		writeJSON(w, http.StatusCreated, lv)
	case strings.HasPrefix(p, "/v2/access/access_levels/"):
		lid := strings.Split(strings.TrimPrefix(p, "/v2/access/access_levels/"), "/")[0]
		lv, ok := m.levels[lid]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, lv)
		} else if r.Method == http.MethodDelete {
			delete(m.levels, lid)
			w.WriteHeader(http.StatusNoContent)
		}
	case p == "/v2/access/scenarios" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{
			"items":  []client.AccessScenario{{ScenarioID: "scn-1", Name: "Lockdown", ScenarioType: "lockdown", State: m.scenarioStat["scn-1"]}},
			"cursor": "",
		})
	case strings.HasPrefix(p, "/v2/access/scenarios/"):
		parts := strings.Split(strings.TrimPrefix(p, "/v2/access/scenarios/"), "/")
		if len(parts) == 2 && parts[1] == "activate" {
			m.scenarioStat[parts[0]] = "active"
			writeJSON(w, http.StatusOK, map[string]string{"state": "active"})
		} else if len(parts) == 2 && parts[1] == "release" {
			m.scenarioStat[parts[0]] = "inactive"
			writeJSON(w, http.StatusOK, map[string]string{"state": "inactive"})
		}

	// --- Calendars ---
	case p == "/v2/access/exception_calendars" && r.Method == http.MethodPost:
		var cal client.ExceptionCalendar
		_ = json.NewDecoder(r.Body).Decode(&cal)
		cal.CalendarID = m.id("cal")
		m.cals[cal.CalendarID] = &cal
		writeJSON(w, http.StatusCreated, cal)
	case strings.HasPrefix(p, "/v2/access/exception_calendars/"):
		cid := strings.TrimPrefix(p, "/v2/access/exception_calendars/")
		cal, ok := m.cals[cid]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, cal)
		} else if r.Method == http.MethodDelete {
			delete(m.cals, cid)
			w.WriteHeader(http.StatusNoContent)
		}

	// --- Helix Types & Events ---
	case p == "/v2/cameras/helix/event_types":
		if r.Method == http.MethodGet {
			items := make([]client.HelixEventType, 0, len(m.helix))
			for _, h := range m.helix {
				items = append(items, *h)
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items, "cursor": ""})
			return
		}
		if r.Method == http.MethodPost {
			var h client.HelixEventType
			_ = json.NewDecoder(r.Body).Decode(&h)
			h.EventTypeUID = m.id("hx")
			m.helix[h.EventTypeUID] = &h
			writeJSON(w, http.StatusCreated, h)
		}
	case strings.HasPrefix(p, "/v2/cameras/helix/event_types/"):
		uid := strings.TrimPrefix(p, "/v2/cameras/helix/event_types/")
		h, ok := m.helix[uid]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, h)
		} else if r.Method == http.MethodDelete {
			delete(m.helix, uid)
			w.WriteHeader(http.StatusNoContent)
		}
	case p == "/v2/cameras/helix/events" && r.Method == http.MethodPost:
		var ev client.HelixEvent
		_ = json.NewDecoder(r.Body).Decode(&ev)
		ev.EventID = m.id("hxe")
		m.helixEvents[ev.EventID] = &ev
		writeJSON(w, http.StatusCreated, ev)
	case strings.HasPrefix(p, "/v2/cameras/helix/events/"):
		eid := strings.TrimPrefix(p, "/v2/cameras/helix/events/")
		ev, ok := m.helixEvents[eid]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, ev)
		} else if r.Method == http.MethodDelete {
			delete(m.helixEvents, eid)
			w.WriteHeader(http.StatusNoContent)
		}

	// --- LPR & People ---
	case p == "/v2/cameras/lpr/license_plates_of_interest":
		if r.Method == http.MethodGet {
			items := make([]client.LicensePlateOfInterest, 0, len(m.lpr))
			for _, v := range m.lpr {
				items = append(items, *v)
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items, "cursor": ""})
		} else if r.Method == http.MethodPost {
			var lp client.LicensePlateOfInterest
			_ = json.NewDecoder(r.Body).Decode(&lp)
			m.lpr[lp.LicensePlate] = &lp
			writeJSON(w, http.StatusCreated, lp)
		}
	case strings.HasPrefix(p, "/v2/cameras/lpr/license_plates_of_interest/"):
		plate := strings.TrimPrefix(p, "/v2/cameras/lpr/license_plates_of_interest/")
		if r.Method == http.MethodDelete {
			delete(m.lpr, plate)
			w.WriteHeader(http.StatusNoContent)
		}
	case p == "/v2/cameras/people/persons_of_interest":
		if r.Method == http.MethodGet {
			items := make([]client.PersonOfInterest, 0, len(m.pois))
			for _, v := range m.pois {
				items = append(items, *v)
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items, "cursor": ""})
		} else if r.Method == http.MethodPost {
			var b struct {
				Label string `json:"label"`
			}
			_ = json.NewDecoder(r.Body).Decode(&b)
			poi := &client.PersonOfInterest{PersonID: m.id("poi"), Label: b.Label}
			m.pois[poi.PersonID] = poi
			writeJSON(w, http.StatusCreated, poi)
		}
	case strings.HasPrefix(p, "/v2/cameras/people/persons_of_interest/"):
		pid := strings.TrimPrefix(p, "/v2/cameras/people/persons_of_interest/")
		if r.Method == http.MethodDelete {
			delete(m.pois, pid)
			w.WriteHeader(http.StatusNoContent)
		}

	// --- Cameras & Inventory ---
	case p == "/v2/cameras/sites":
		writeJSON(w, http.StatusOK, map[string]any{"items": []client.CameraSite{{SiteID: "site-1", Name: "HQ", Path: "HQ"}}, "cursor": ""})
	case p == "/v2/cameras":
		writeJSON(w, http.StatusOK, map[string]any{"items": []client.Camera{{CameraID: "cam-1", Name: "Lobby Cam", Model: "CD62-E", SiteID: "site-1", SiteName: "HQ", Status: "Live"}}, "cursor": ""})
	case p == "/v2/access/doors":
		writeJSON(w, http.StatusOK, map[string]any{"items": []client.AccessDoor{{DoorID: "door-1", Name: "Front Door", Site: &client.SiteRef{SiteID: "site-1", Name: "HQ"}}}, "cursor": ""})
	case strings.HasPrefix(p, "/v2/cameras/") && strings.HasSuffix(p, "/cloud_backup/settings"):
		camID := strings.TrimSuffix(strings.TrimPrefix(p, "/v2/cameras/"), "/cloud_backup/settings")
		if r.Method == http.MethodPut {
			var cb client.CloudBackupSettings
			_ = json.NewDecoder(r.Body).Decode(&cb)
			cb.CameraID = camID
			m.backups[camID] = &cb
			writeJSON(w, http.StatusOK, cb)
		} else if r.Method == http.MethodGet {
			cb, ok := m.backups[camID]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, cb)
		}
	case strings.HasPrefix(p, "/v2/cameras/") && strings.HasSuffix(p, "/audio"):
		camID := strings.TrimSuffix(strings.TrimPrefix(p, "/v2/cameras/"), "/audio")
		if r.Method == http.MethodPost {
			var b struct {
				Enabled bool `json:"enabled"`
			}
			_ = json.NewDecoder(r.Body).Decode(&b)
			m.audio[camID] = &client.CameraAudioStatus{CameraID: camID, Enabled: b.Enabled}
			writeJSON(w, http.StatusOK, m.audio[camID])
		} else if r.Method == http.MethodGet {
			a, ok := m.audio[camID]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, a)
		}
	case strings.HasPrefix(p, "/v2/analytics/cameras/") && strings.HasSuffix(p, "/mqtt_configs"):
		camID := strings.TrimSuffix(strings.TrimPrefix(p, "/v2/analytics/cameras/"), "/mqtt_configs")
		if r.Method == http.MethodPut {
			var mq client.CameraMQTTConfig
			_ = json.NewDecoder(r.Body).Decode(&mq)
			mq.CameraID = camID
			m.mqtt[camID] = &mq
			writeJSON(w, http.StatusOK, mq)
		} else if r.Method == http.MethodGet {
			mq, ok := m.mqtt[camID]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			cp := *mq
			cp.ClientPassword = ""
			writeJSON(w, http.StatusOK, cp)
		}
	case p == "/v2/guest/deny_lists":
		sid := r.URL.Query().Get("site_id")
		switch r.Method {
		case http.MethodPost:
			_ = r.ParseMultipartForm(4 << 20)
			sid = r.FormValue("site_id")
			f, _, _ := r.FormFile("file")
			raw, _ := io.ReadAll(f)
			f.Close()
			rows, _ := csv.NewReader(strings.NewReader(string(raw))).ReadAll()
			var entries []client.GuestDenyListEntry
			for _, row := range rows[1:] {
				entries = append(entries, client.GuestDenyListEntry{FirstName: row[0], LastName: row[1], DateOfBirth: row[2], Description: row[3]})
			}
			m.deny[sid] = &client.GuestDenyList{SiteID: sid, Entries: entries}
			writeJSON(w, http.StatusCreated, map[string]any{"org_id": "org-1", "base64_ascii_error_csv": nil})
		case http.MethodGet:
			dl := m.deny[sid]
			var items []client.GuestDenyListEntry
			if dl != nil {
				items = dl.Entries
			}
			writeJSON(w, http.StatusOK, map[string]any{"org_id": "org-1", "items": items, "cursor": ""})
		case http.MethodDelete:
			delete(m.deny, sid)
			w.WriteHeader(http.StatusNoContent)
		}
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func TestProviderTerraformLifecycle(t *testing.T) {
	tfBin, err := exec.LookPath("terraform")
	if err != nil {
		t.Skip("terraform binary not found in PATH")
	}

	tmpDir := t.TempDir()
	binDir := filepath.Join(tmpDir, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}

	build := exec.Command("go", "build", "-o", filepath.Join(binDir, "terraform-provider-verkada"), "../..")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("failed to build provider: %v\n%s", err, string(out))
	}

	mock := newTestMockAPI()
	ts := httptest.NewServer(mock)
	defer ts.Close()

	workDir := filepath.Join(tmpDir, "work")
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		t.Fatal(err)
	}

	tfrc := fmt.Sprintf(`provider_installation {
  dev_overrides {
    "registry.terraform.io/taromurata/verkada" = %q
  }
  direct {}
}
`, binDir)
	tfrcPath := filepath.Join(tmpDir, "dev.tfrc")
	_ = os.WriteFile(tfrcPath, []byte(tfrc), 0o644)

	mainTF := fmt.Sprintf(`terraform {
  required_providers {
    verkada = {
      source = "taromurata/verkada"
    }
  }
}

provider "verkada" {
  api_key       = "test-key"
  audio_api_key = "test-audio-key"
  base_url      = %q
}

data "verkada_camera_sites" "all" {}
data "verkada_cameras" "all" {}
data "verkada_access_doors" "all" {}

# Day-0 Generic API Data Source with automatic multi-page cursor pagination!
data "verkada_api_request" "future_list" {
  path     = "/v2/future_feature/policies"
  paginate = true
}

resource "verkada_user" "u1" {
  email      = "jane@example.com"
  first_name = "Jane"
  last_name  = "Doe"
  department = "Security"
}

resource "verkada_access_user" "u1" {
  user_id    = verkada_user.u1.id
  ble_unlock = true
  entry_code = "123456"
}

resource "verkada_access_card" "c1" {
  user_id       = verkada_user.u1.id
  type          = "STANDARD_26_BIT"
  card_number   = "10042"
  facility_code = "55"
}

resource "verkada_access_license_plate" "lp1" {
  user_id              = verkada_user.u1.id
  license_plate_number = "DEV999"
  name                 = "Jane Car"
}

resource "verkada_access_mfa_code" "mfa1" {
  user_id = verkada_user.u1.id
  code    = "884422"
}

resource "verkada_access_qr_code" "qr1" {
  user_id       = verkada_user.u1.id
  encoding_type = "NONE"
  qr_code       = "QR-JANE-01"
}

resource "verkada_access_group" "g1" {
  name     = "Admins"
  user_ids = [verkada_user.u1.id]
}

resource "verkada_access_level" "l1" {
  name          = "Main Lobby"
  sites         = [data.verkada_camera_sites.all.sites[0].site_id]
  doors         = [data.verkada_access_doors.all.doors[0].door_id]
  access_groups = [verkada_access_group.g1.id]
  schedule_events = [{
    start_time = "08:00"
    end_time   = "18:00"
    by_day     = ["Monday"]
  }]
}

resource "verkada_access_scenario_state" "scn1" {
  scenario_id = "scn-1"
  active      = true
}

resource "verkada_exception_calendar" "cal1" {
  name  = "Holidays"
  doors = [data.verkada_access_doors.all.doors[0].door_id]
  exceptions = [{
    date        = "2027-01-01"
    door_status = "locked"
    start_time  = "00:00:00"
    end_time    = "23:59:59"
  }]
}

resource "verkada_helix_event_type" "h1" {
  name         = "pos_sale"
  event_schema = { total = "float", cashier = "string" }
}

resource "verkada_helix_event" "he1" {
  event_type_uid  = verkada_helix_event_type.h1.id
  camera_id       = data.verkada_cameras.all.cameras[0].camera_id
  occurred_at     = "2026-10-01T12:00:00Z"
  flagged         = true
  attributes_json = jsonencode({ total = 42.5, cashier = "Jane" })
}

resource "verkada_lpr_license_plate_of_interest" "p1" {
  license_plate = "ABC123"
  description   = "Delivery van"
}

resource "verkada_person_of_interest" "poi1" {
  label        = "VIP Guest"
  base64_image = "ZmFrZS1pbWFnZQ=="
}

resource "verkada_camera_cloud_backup" "cb1" {
  camera_id       = data.verkada_cameras.all.cameras[0].camera_id
  enabled         = true
  backup_days     = ["Monday", "Tuesday"]
  backup_start    = "00:00:00"
  backup_end      = "24:00:00"
  upload_start    = "01:00:00"
  upload_end      = "05:00:00"
  video_quality   = "HIGH_QUALITY"
  video_to_upload = "MOTION"
}

resource "verkada_camera_audio" "a1" {
  camera_id = data.verkada_cameras.all.cameras[0].camera_id
  enabled   = true
}

resource "verkada_camera_mqtt_config" "m1" {
  camera_id        = data.verkada_cameras.all.cameras[0].camera_id
  broker_host_port = "mqtt.example.com:8883"
  broker_cert      = "CERT"
  client_username  = "user"
}

resource "verkada_guest_deny_list" "d1" {
  entries = [{
    first_name    = "Bad"
    last_name     = "Actor"
    date_of_birth = "1990-01-01"
    description   = "Denied"
  }]
}

# Day-0 Generic API Resource managing a brand-new hypothetical Verkada endpoint!
resource "verkada_api_resource" "future_policy" {
  path          = "/v2/future_feature/policies"
  create_method = "POST"
  read_path     = "/v2/future_feature/policies/{id}"
  update_method = "PATCH"
  delete_method = "DELETE"
  id_attribute  = "policy_id"

  body = jsonencode({
    name    = "After-Hours Perimeter"
    enabled = true
  })

  response_export_values = {
    status = "status"
  }
}

# Provider-Defined HCL Functions (Terraform 1.8+)
output "eu_url" {
  value = provider::verkada::region_url("eu")
}

output "mapped_ids" {
  value = provider::verkada::map_ids(["a", "b", "c"], { a = "target-a", c = "target-c" })
}

output "paginated_count" {
  value = data.verkada_api_request.future_list.item_count
}

output "future_policy_status" {
  value = verkada_api_resource.future_policy.output["status"]
}
`, ts.URL)
	_ = os.WriteFile(filepath.Join(workDir, "main.tf"), []byte(mainTF), 0o644)

	runTF := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(tfBin, args...)
		cmd.Dir = workDir
		cmd.Env = append(os.Environ(), "TF_CLI_CONFIG_FILE="+tfrcPath, "TF_IN_AUTOMATION=true")
		var buf bytes.Buffer
		cmd.Stdout = &buf
		cmd.Stderr = &buf
		if err := cmd.Run(); err != nil {
			t.Fatalf("terraform %v failed: %v\n%s", args, err, buf.String())
		}
		return buf.String()
	}

	// 1. Apply all 19 resources + 4 data sources + 3 provider functions
	applyOut := runTF("apply", "-no-color", "-auto-approve")
	if !strings.Contains(applyOut, "19 added, 0 changed, 0 destroyed") {
		t.Fatalf("unexpected apply output:\n%s", applyOut)
	}
	if !strings.Contains(applyOut, `eu_url = "https://api.eu.verkada.com"`) {
		t.Fatalf("missing region_url function output:\n%s", applyOut)
	}
	if !strings.Contains(applyOut, `paginated_count = 2`) {
		t.Fatalf("expected verkada_api_request to paginate 2 items:\n%s", applyOut)
	}
	if !strings.Contains(applyOut, `future_policy_status = "active"`) {
		t.Fatalf("expected verkada_api_resource exported output:\n%s", applyOut)
	}

	// 2. Re-plan to verify zero drift across ALL 19 resources including verkada_api_resource
	planOut := runTF("plan", "-no-color", "-detailed-exitcode")
	if !strings.Contains(planOut, "No changes.") {
		t.Fatalf("expected zero drift, got:\n%s", planOut)
	}

	// 3. Simulate out-of-band drift on the generic verkada_api_resource and verify Terraform detects & fixes it!
	mock.mu.Lock()
	for _, pol := range mock.futurePols {
		pol["enabled"] = false
	}
	mock.mu.Unlock()

	driftFixOut := runTF("apply", "-no-color", "-auto-approve")
	if !strings.Contains(driftFixOut, "0 added, 1 changed, 0 destroyed") {
		t.Fatalf("expected verkada_api_resource drift to be detected and remediated:\n%s", driftFixOut)
	}

	// 4. Destroy cleanly
	destroyOut := runTF("destroy", "-no-color", "-auto-approve")
	if !strings.Contains(destroyOut, "19 destroyed") {
		t.Fatalf("unexpected destroy output:\n%s", destroyOut)
	}
}
