package relay

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/jacksonopp/openwaves/internal/activity"
)

const heartbeatInterval = 30 * time.Second

func runHeartbeat(ctx context.Context, s *Session) {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sendHeartbeat(ctx, s)
		}
	}
}

func sendHeartbeat(ctx context.Context, s *Session) {
	pol := activity.ProofOfListen{
		Type:          "ProofOfListen",
		Actor:         s.selfURL,
		Object:        s.sourceURL,
		ListenerCount: s.listenerCount(),
		Timestamp:     time.Now().Format(time.RFC3339),
	}

	if s.privKey != nil {
		h := sha256.Sum256([]byte(pol.SignableString()))
		sig, err := s.privKey.Sign(rand.Reader, h[:], crypto.SHA256)
		if err != nil {
			slog.Error("relay: heartbeat sign error", "username", s.username, "err", err)
			return
		}
		pol.Signature = base64.StdEncoding.EncodeToString(sig)
	}

	body, err := json.Marshal(pol)
	if err != nil {
		slog.Error("relay: heartbeat marshal error", "username", s.username, "err", err)
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.sourceURL+"/inbox", bytes.NewReader(body))
	if err != nil {
		slog.Error("relay: heartbeat request error", "username", s.username, "err", err)
		return
	}
	req.Header.Set("Content-Type", "application/activity+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		slog.Error("relay: heartbeat POST error", "username", s.username, "err", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		slog.Warn("relay: heartbeat POST returned non-2xx status", "status", resp.StatusCode, "username", s.username)
	}
}
