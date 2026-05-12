package admin

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jacksonopp/openwaves/internal/inbox"
	"github.com/jacksonopp/openwaves/internal/keystore"
	"github.com/jacksonopp/openwaves/internal/registration"
)

func testRegHandler(t *testing.T, regStore registration.Store) http.Handler {
	cfg, store, followerStore, relayMgr, stream, bcMgr, _ := testSetup()
	ks := keystore.NewStore(t.TempDir())
	als := inbox.NewMemoryAllowlistStore()
	bs := inbox.NewMemoryBlockStore()
	return Handler(cfg, store, followerStore, relayMgr, stream, bcMgr, ks, als, bs, regStore, nil, "")
}

func TestListRegistrations(t *testing.T) {
	regStore := registration.NewMemoryStore()
	regStore.Create("user1", "User One", "")   //nolint:errcheck
	regStore.Create("user2", "User Two", "")   //nolint:errcheck
	h := testRegHandler(t, regStore)

	rr := doRequest(h, http.MethodGet, "/admin/registrations", nil, "test-key")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var records []registration.RegistrationRecord
	if err := json.NewDecoder(rr.Body).Decode(&records); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(records) != 2 {
		t.Errorf("expected 2 records, got %d", len(records))
	}
}

func TestListRegistrationsByStatus(t *testing.T) {
	regStore := registration.NewMemoryStore()
	regStore.Create("pending-user", "Pending", "")          //nolint:errcheck
	rec, _ := regStore.Create("approved-user", "Approved", "")
	regStore.UpdateStatus(rec.ID, registration.StatusApproved) //nolint:errcheck
	h := testRegHandler(t, regStore)

	// all → 2
	rr := doRequest(h, http.MethodGet, "/admin/registrations?status=all", nil, "test-key")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var all []registration.RegistrationRecord
	json.NewDecoder(rr.Body).Decode(&all) //nolint:errcheck
	if len(all) != 2 {
		t.Errorf("expected 2 total records, got %d", len(all))
	}

	// approved → 1
	rr2 := doRequest(h, http.MethodGet, "/admin/registrations?status=approved", nil, "test-key")
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr2.Code)
	}
	var approved []registration.RegistrationRecord
	json.NewDecoder(rr2.Body).Decode(&approved) //nolint:errcheck
	if len(approved) != 1 {
		t.Errorf("expected 1 approved record, got %d", len(approved))
	}
}

func TestApproveRegistration(t *testing.T) {
	regStore := registration.NewMemoryStore()
	rec, _ := regStore.Create("newbroadcaster", "New Broadcaster", "A great station")
	h := testRegHandler(t, regStore)

	rr := doRequest(h, http.MethodPost, "/admin/registrations/1/approve", nil, "test-key")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body: %s)", rr.Code, rr.Body.String())
	}

	updated, err := regStore.Get(rec.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Status != registration.StatusApproved {
		t.Errorf("expected status %q, got %q", registration.StatusApproved, updated.Status)
	}
}

func TestRejectRegistration(t *testing.T) {
	regStore := registration.NewMemoryStore()
	rec, _ := regStore.Create("rejectme", "Reject Me", "")
	h := testRegHandler(t, regStore)

	rr := doRequest(h, http.MethodPost, "/admin/registrations/1/reject", nil, "test-key")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body: %s)", rr.Code, rr.Body.String())
	}

	updated, err := regStore.Get(rec.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Status != registration.StatusRejected {
		t.Errorf("expected status %q, got %q", registration.StatusRejected, updated.Status)
	}
}

func TestApproveNotFound(t *testing.T) {
	regStore := registration.NewMemoryStore()
	h := testRegHandler(t, regStore)

	rr := doRequest(h, http.MethodPost, "/admin/registrations/999/approve", nil, "test-key")
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}
