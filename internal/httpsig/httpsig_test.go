package httpsig_test

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jacksonopp/openwaves/internal/httpsig"
)

// generateKey creates a fresh RSA-2048 key pair for use in tests.
func generateKey(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey: %v", err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatalf("MarshalPKIXPublicKey: %v", err)
	}
	pubPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}))
	return priv, pubPEM
}

// actorServer starts a test HTTP server that returns an ActivityPub actor JSON
// containing the given public key PEM at the given inbox URL.
func actorServer(t *testing.T, pubPEM string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor := map[string]interface{}{
			"inbox": "http://" + r.Host + "/inbox",
			"publicKey": map[string]string{
				"id":           "http://" + r.Host + "/actor#main-key",
				"owner":        "http://" + r.Host + "/actor",
				"publicKeyPem": pubPEM,
			},
		}
		w.Header().Set("Content-Type", "application/activity+json")
		json.NewEncoder(w).Encode(actor)
	}))
	return srv
}

func TestSign_AddsRequiredHeaders(t *testing.T) {
	priv, _ := generateKey(t)
	body := []byte(`{"type":"Follow"}`)
	req, _ := http.NewRequest(http.MethodPost, "http://target.example.com/inbox", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/activity+json")

	if err := httpsig.Sign(req, body, "http://source.example.com/actor#main-key", priv); err != nil {
		t.Fatalf("Sign returned error: %v", err)
	}

	for _, h := range []string{"Date", "Signature"} {
		if req.Header.Get(h) == "" {
			t.Errorf("expected %s header to be set after Sign", h)
		}
	}
	// Digest is set by the signer library as a side effect of signing.
	if req.Header.Get("Digest") == "" {
		t.Errorf("expected Digest header to be set after Sign")
	}
}

func TestVerify_ValidSignature(t *testing.T) {
	priv, pubPEM := generateKey(t)
	srv := actorServer(t, pubPEM)
	defer srv.Close()

	body := []byte(`{"type":"Follow","actor":"` + srv.URL + `"}`)
	keyID := srv.URL + "/actor#main-key"

	req, _ := http.NewRequest(http.MethodPost, "http://dest.example.com/inbox", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/activity+json")
	req.Header.Set("Host", "dest.example.com")

	if err := httpsig.Sign(req, body, keyID, priv); err != nil {
		t.Fatalf("Sign: %v", err)
	}

	v := httpsig.NewVerifier()
	if err := v.Verify(req, body); err != nil {
		t.Errorf("Verify returned unexpected error: %v", err)
	}
}

func TestVerify_TamperedBody(t *testing.T) {
	priv, pubPEM := generateKey(t)
	srv := actorServer(t, pubPEM)
	defer srv.Close()

	body := []byte(`{"type":"Follow"}`)
	keyID := srv.URL + "/actor#main-key"

	req, _ := http.NewRequest(http.MethodPost, "http://dest.example.com/inbox", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/activity+json")
	req.Header.Set("Host", "dest.example.com")

	if err := httpsig.Sign(req, body, keyID, priv); err != nil {
		t.Fatalf("Sign: %v", err)
	}

	// Tamper the body after signing.
	tamperedBody := []byte(`{"type":"Follow","extra":"tampered"}`)
	if err := httpsig.NewVerifier().Verify(req, tamperedBody); err == nil {
		t.Error("expected Verify to fail on tampered body, but it succeeded")
	}
}

func TestVerify_ExpiredDate(t *testing.T) {
	priv, pubPEM := generateKey(t)
	srv := actorServer(t, pubPEM)
	defer srv.Close()

	body := []byte(`{"type":"Follow"}`)
	keyID := srv.URL + "/actor#main-key"

	req, _ := http.NewRequest(http.MethodPost, "http://dest.example.com/inbox", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/activity+json")
	req.Header.Set("Host", "dest.example.com")

	// Set Date header to 60 seconds in the past before signing.
	req.Header.Set("Date", time.Now().Add(-60*time.Second).UTC().Format(http.TimeFormat))

	if err := httpsig.Sign(req, body, keyID, priv); err != nil {
		t.Fatalf("Sign: %v", err)
	}

	if err := httpsig.NewVerifier().Verify(req, body); err == nil {
		t.Error("expected Verify to fail for expired Date, but it succeeded")
	}
}

func TestVerify_MissingSignature(t *testing.T) {
	body := []byte(`{"type":"Follow"}`)
	req, _ := http.NewRequest(http.MethodPost, "http://dest.example.com/inbox", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/activity+json")
	// No Signature header.

	if err := httpsig.NewVerifier().Verify(req, body); err == nil {
		t.Error("expected Verify to fail when Signature header is absent, but it succeeded")
	}
}
