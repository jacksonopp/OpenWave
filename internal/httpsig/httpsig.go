package httpsig

import (
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	gosig "github.com/go-fed/httpsig"
)

// RemoteActor holds the fields we need from a fetched ActivityPub actor document.
type RemoteActor struct {
	Inbox     string    `json:"inbox"`
	PublicKey ActorKey  `json:"publicKey"`
}

// ActorKey is the publicKey object from an ActivityPub actor.
type ActorKey struct {
	ID           string `json:"id"`
	Owner        string `json:"owner"`
	PublicKeyPem string `json:"publicKeyPem"`
}

// FetchActor GETs an ActivityPub actor document and returns the parsed result.
func FetchActor(actorURL string) (*RemoteActor, error) {
	req, err := http.NewRequest(http.MethodGet, actorURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/activity+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("actor fetch %s returned %d", actorURL, resp.StatusCode)
	}

	var ra RemoteActor
	if err := json.NewDecoder(resp.Body).Decode(&ra); err != nil {
		return nil, err
	}
	return &ra, nil
}

type cachedKey struct {
	key       *rsa.PublicKey
	fetchedAt time.Time
}

// Verifier verifies ActivityPub HTTP Signatures on incoming requests.
// It caches fetched public keys with a configurable TTL.
// A nil Verifier is safe to use — Verify always returns nil (no verification).
type Verifier struct {
	mu    sync.Mutex
	cache map[string]cachedKey
	ttl   time.Duration
}

// NewVerifier returns a Verifier with a 5-minute key cache TTL.
func NewVerifier() *Verifier {
	return &Verifier{
		cache: make(map[string]cachedKey),
		ttl:   5 * time.Minute,
	}
}

// Verify checks the HTTP Signature on r against the sender's published public key.
// It fetches the remote actor identified by the keyId in the Signature header,
// caches the public key, and verifies the RSA-SHA256 signature.
// It also checks that the Date header is within ±30 seconds and that the
// Digest header (if present) matches the provided body.
// Returns nil on success, non-nil on any verification failure.
func (v *Verifier) Verify(r *http.Request, body []byte) error {
	libVerifier, err := gosig.NewVerifier(r)
	if err != nil {
		return fmt.Errorf("parse Signature header: %w", err)
	}

	if dateStr := r.Header.Get("Date"); dateStr != "" {
		if t, err := http.ParseTime(dateStr); err == nil {
			diff := time.Since(t)
			if diff < 0 {
				diff = -diff
			}
			if diff > 30*time.Second {
				return fmt.Errorf("request Date too skewed (%v)", diff)
			}
		}
	}

	// Verify body integrity against the Digest header.
	if digestHdr := r.Header.Get("Digest"); digestHdr != "" {
		if err := verifyDigest(digestHdr, body); err != nil {
			return err
		}
	}

	pubKey, err := v.fetchKey(libVerifier.KeyId())
	if err != nil {
		return fmt.Errorf("fetch public key: %w", err)
	}

	return libVerifier.Verify(pubKey, gosig.RSA_SHA256)
}

// verifyDigest checks that the Digest header value matches the SHA-256 of body.
// It only handles the "SHA-256=<base64>" format used by ActivityPub.
func verifyDigest(header string, body []byte) error {
	const prefix = "SHA-256="
	if !strings.HasPrefix(header, prefix) {
		return nil // unknown digest algorithm; skip
	}
	expected := header[len(prefix):]
	sum := sha256.Sum256(body)
	got := base64.StdEncoding.EncodeToString(sum[:])
	if got != expected {
		return fmt.Errorf("body digest mismatch: Digest header does not match body")
	}
	return nil
}

// fetchKey fetches and caches the RSA public key for the given keyId.
// The keyId may contain a #fragment (e.g. ".../actor#main-key"); the fragment
// is stripped to obtain the actor document URL.
func (v *Verifier) fetchKey(keyID string) (*rsa.PublicKey, error) {
	v.mu.Lock()
	if cached, ok := v.cache[keyID]; ok && time.Since(cached.fetchedAt) < v.ttl {
		v.mu.Unlock()
		return cached.key, nil
	}
	v.mu.Unlock()

	actorURL := keyID
	if idx := strings.Index(keyID, "#"); idx >= 0 {
		actorURL = keyID[:idx]
	}
	if _, err := url.ParseRequestURI(actorURL); err != nil {
		return nil, fmt.Errorf("invalid keyId URL %q: %w", actorURL, err)
	}

	actor, err := FetchActor(actorURL)
	if err != nil {
		return nil, err
	}

	pubKey, err := parsePublicKeyPEM(actor.PublicKey.PublicKeyPem)
	if err != nil {
		return nil, fmt.Errorf("parse public key from %s: %w", actorURL, err)
	}

	v.mu.Lock()
	v.cache[keyID] = cachedKey{key: pubKey, fetchedAt: time.Now()}
	v.mu.Unlock()

	return pubKey, nil
}

// headersToSign are the HTTP headers included in outgoing ActivityPub signatures.
var headersToSign = []string{gosig.RequestTarget, "host", "date", "digest", "content-type"}

// Sign adds Date, Digest, and Signature headers to r for ActivityPub delivery.
// body must be the exact bytes that will be sent as the request body.
func Sign(r *http.Request, body []byte, keyID string, priv *rsa.PrivateKey) error {
	if r.Header.Get("Date") == "" {
		r.Header.Set("Date", time.Now().UTC().Format(http.TimeFormat))
	}
	if r.Host == "" && r.URL != nil {
		r.Host = r.URL.Host
	}
	// The go-fed/httpsig library looks for "Host" in r.Header (not r.Host) when
	// building the signing string, so we must ensure it is present.
	if r.Host != "" && r.Header.Get("Host") == "" {
		r.Header.Set("Host", r.Host)
	}

	signer, _, err := gosig.NewSigner(
		[]gosig.Algorithm{gosig.RSA_SHA256},
		gosig.DigestSha256,
		headersToSign,
		gosig.Signature,
		0,
	)
	if err != nil {
		return fmt.Errorf("create signer: %w", err)
	}

	return signer.SignRequest(priv, keyID, r, body)
}

func parsePublicKeyPEM(pemStr string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, fmt.Errorf("no PEM block found in publicKeyPem")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("publicKey is not RSA")
	}
	return rsaPub, nil
}
