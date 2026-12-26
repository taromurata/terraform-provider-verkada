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

// lightweight mock Verkada v2 API server for standalone provider integration tests
type testMockAPI struct {
	mu       sync.Mutex
	seq      atomic.Uint64
	users    map[string]*client.CoreUser
	accUsers map[string]*client.AccessUserDetail
	groups   map[string]*client.AccessGroup
	levels   map[string]*client.AccessLevel
	cals     map[string]*client.ExceptionCalendar
	helix    map[string]*client.HelixEventType
	lpr      map[string]*client.LicensePlateOfInterest
	backups  map[string]*client.CloudBackupSettings
	audio    map[string]*client.CameraAudioStatus
	mqtt     map[string]*client.CameraMQTTConfig
	deny     map[string]*client.GuestDenyList
}

func newTestMockAPI() *testMockAPI {
	return &testMockAPI{
		users:    map[string]*client.CoreUser{},
		accUsers: map[string]*client.AccessUserDetail{},
		groups:   map[string]*client.AccessGroup{},
		levels:   map[string]*client.AccessLevel{},
		cals:     map[string]*client.ExceptionCalendar{},
		helix:    map[string]*client.HelixEventType{},
		lpr:      map[string]*client.LicensePlateOfInterest{},
		backups:  map[string]*client.CloudBackupSettings{},
		audio:    map[string]*client.CameraAudioStatus{},
		mqtt:     map[string]*client.CameraMQTTConfig{},
		deny:     map[string]*client.GuestDenyList{},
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
		}

	case p == "/v2/access/access_groups" && r.Method == http.MethodPost:
		var b struct {
			Name string `json:"name"`
		}
		_ = json.NewDecoder(r.Body).Decode(&b)
		id := m.id("grp")
		g := &client.AccessGroup{GroupID: id, Name: b.Name, UserIDs: []string{}}
		m.groups[id] = g
		writeJSON(w, http.StatusCreated, g)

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

	case p == "/v2/cameras/helix/event_types" && r.Method == http.MethodPost:
		var h client.HelixEventType
		_ = json.NewDecoder(r.Body).Decode(&h)
		h.EventTypeUID = m.id("hx")
		m.helix[h.EventTypeUID] = &h
		writeJSON(w, http.StatusCreated, h)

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

	case p == "/v2/cameras/sites":
		writeJSON(w, http.StatusOK, map[string]any{
			"items":  []client.CameraSite{{SiteID: "site-1", Name: "HQ", Path: "HQ"}},
			"cursor": "",
		})

	case p == "/v2/cameras":
		writeJSON(w, http.StatusOK, map[string]any{
			"items":  []client.Camera{{CameraID: "cam-1", Name: "Lobby Cam", Model: "CD62-E", SiteID: "site-1", SiteName: "HQ", Status: "Live"}},
			"cursor": "",
		})

	case p == "/v2/access/doors":
		writeJSON(w, http.StatusOK, map[string]any{
			"items":  []client.AccessDoor{{DoorID: "door-1", Name: "Front Door", Site: &client.SiteRef{SiteID: "site-1", Name: "HQ"}}},
			"cursor": "",
		})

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

resource "verkada_exception_calendar" "c1" {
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

resource "verkada_lpr_license_plate_of_interest" "p1" {
  license_plate = "ABC123"
  description   = "Delivery van"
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

	// Apply all 11 resources + 3 data sources
	applyOut := runTF("apply", "-no-color", "-auto-approve")
	if !strings.Contains(applyOut, "11 added, 0 changed, 0 destroyed") {
		t.Fatalf("unexpected apply output:\n%s", applyOut)
	}

	// Re-plan to verify zero drift
	planOut := runTF("plan", "-no-color", "-detailed-exitcode")
	if !strings.Contains(planOut, "No changes.") {
		t.Fatalf("expected zero drift, got:\n%s", planOut)
	}

	// Destroy cleanly
	destroyOut := runTF("destroy", "-no-color", "-auto-approve")
	if !strings.Contains(destroyOut, "11 destroyed") {
		t.Fatalf("unexpected destroy output:\n%s", destroyOut)
	}
}
