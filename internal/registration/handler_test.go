package registration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jacksonopp/openwaves/internal/broadcaster"
	"github.com/jacksonopp/openwaves/internal/config"
	"github.com/jacksonopp/openwaves/internal/keystore"
)

func doRegisterRequest(h http.HandlerFunc, body interface{}) *httptest.ResponseRecorder {
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h(rr, req)
	return rr
}

func newTestConfig(policy config.RegistrationPolicy) *config.Config {
	return &config.Config{
		Domain:       "example.com",
		Scheme:       "http",
		Registration: policy,
		Stations: []config.StationConfig{
			{Username: "existing-station", Name: "Existing"},
		},
	}
}

func TestRegisterDisabled(t *testing.T) {
	cfg := newTestConfig(config.RegistrationDisabled)
	regStore := NewMemoryStore()
	ks := keystore.NewStore(t.TempDir())
	bcMgr := broadcaster.NewManager()
	h := RegisterHandler(cfg, regStore, ks, bcMgr, nil)

	rr := doRegisterRequest(h, map[string]string{"username": "newuser"})
	if rr.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", rr.Code)
	}
}

func TestRegisterAdminOnly(t *testing.T) {
	cfg := newTestConfig(config.AdminOnly)
	regStore := NewMemoryStore()
	ks := keystore.NewStore(t.TempDir())
	bcMgr := broadcaster.NewManager()
	h := RegisterHandler(cfg, regStore, ks, bcMgr, nil)

	rr := doRegisterRequest(h, map[string]string{"username": "newuser"})
	if rr.Code != http.StatusForbidden {
		t.Errorf("expected 403 for admin_only policy, got %d", rr.Code)
	}
}

func TestRegisterOpen(t *testing.T) {
	cfg := newTestConfig(config.Open)
	cfg.Registration = config.Open
	regStore := NewMemoryStore()
	ks := keystore.NewStore(t.TempDir())
	bcMgr := broadcaster.NewManager()
	h := RegisterHandler(cfg, regStore, ks, bcMgr, nil)

	rr := doRegisterRequest(h, map[string]string{
		"username":     "newuser",
		"display_name": "New User",
	})
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (body: %s)", rr.Code, rr.Body.String())
	}
	registry := cfg.Registry()
	if _, ok := registry["newuser"]; !ok {
		t.Error("expected station 'newuser' to be in registry")
	}
}

func TestRegisterApproval(t *testing.T) {
	cfg := newTestConfig(config.RegistrationApproval)
	regStore := NewMemoryStore()
	ks := keystore.NewStore(t.TempDir())
	bcMgr := broadcaster.NewManager()
	h := RegisterHandler(cfg, regStore, ks, bcMgr, nil)

	rr := doRegisterRequest(h, map[string]string{
		"username":     "pendinguser",
		"display_name": "Pending User",
	})
	if rr.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d (body: %s)", rr.Code, rr.Body.String())
	}

	records, _ := regStore.ListByStatus(StatusPending)
	if len(records) != 1 || records[0].Username != "pendinguser" {
		t.Errorf("expected 1 pending record for 'pendinguser', got %d", len(records))
	}
}

func TestRegisterDuplicateUsername(t *testing.T) {
	cfg := newTestConfig(config.Open)
	regStore := NewMemoryStore()
	ks := keystore.NewStore(t.TempDir())
	bcMgr := broadcaster.NewManager()
	h := RegisterHandler(cfg, regStore, ks, bcMgr, nil)

	rr := doRegisterRequest(h, map[string]string{"username": "existing-station"})
	if rr.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", rr.Code)
	}
}

func TestRegisterInvalidUsername(t *testing.T) {
	cfg := newTestConfig(config.Open)
	regStore := NewMemoryStore()
	ks := keystore.NewStore(t.TempDir())
	bcMgr := broadcaster.NewManager()
	h := RegisterHandler(cfg, regStore, ks, bcMgr, nil)

	invalidUsernames := []string{
		"ab",                                          // too short
		"this-is-a-very-long-username-exceeds-32-chars", // too long
		"bad username",                                // space
		"",                                            // empty
	}

	for _, uname := range invalidUsernames {
		rr := doRegisterRequest(h, map[string]string{"username": uname})
		if rr.Code != http.StatusBadRequest {
			t.Errorf("username %q: expected 400, got %d", uname, rr.Code)
		}
	}
}
