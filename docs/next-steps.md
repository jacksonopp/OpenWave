# OpenWaves — Next Steps

This document outlines the planned work after completing the core protocol implementation (Steps 1–6).

---

## ✅ 6. Admin Web UI

**Done.** A React + Vite SPA is embedded in the Go binary and served at `/admin/ui/`. The UI was subsequently redesigned to match the Figma spec (see [`docs/admin-ui-design.md`](./admin-ui-design.md)):

- Two-panel layout: fixed 256px sidebar with nav (Overview, Streams, Moderation, Federation) + scrollable main content
- **TanStack Router** for client-side routing; **TanStack Query** for data polling (`refetchInterval: 3000`); **CSS Modules** for scoped styles
- `StreamsPage` — live station list with per-card controls (Monitor inline HLS player, relay/ingest settings, stop)
- `OverviewPage` — station stats + live log feed
- Light theme with indigo accent (`#6366f1`) per Figma design

**Dynamic channels + audio input** were also added (see `docs/get-started.md § 5` for the full API):

- Channels can be created/deleted at runtime via `POST/DELETE /admin/channels` — no `config.yaml` edit required; persisted in `channels.json`
- `stream/start` now auto-starts ingest (defaulting to silence); `stream/stop` auto-stops ingest before terminating
- `StationStatus` includes `audioInput` and `isStatic` fields
- `CreateChannelModal` in the UI replaces `StartStreamModal`; `StreamCard` has an audio input selector (Silence / Test Tone / File) and a delete button for dynamic channels
- `keystore.Store` (thread-safe) replaces the raw `map[string]*rsa.PrivateKey` throughout the server

See `internal/adminui/`, `internal/broadcaster/`, `internal/config/`, `internal/keystore/`, and `ui/` for the implementation.

---

## ✅ 7. Docker Packaging

**Done.** A single image (`ghcr.io/jacksonopp/openwaves`) contains both the `server` and `relay` binaries, the embedded admin UI, and `ffmpeg` for the Start Ingest feature. Keys are persisted via named Docker volumes; config is bind-mounted. The GitHub Actions workflow (`.github/workflows/docker.yml`) publishes `latest` on pushes to `main` and semver tags on `v*.*.*` git tags; PRs build but do not push. See `docs/get-started.md § 7` for the full quick-start, standalone run commands, Compose structure, and publishing details. New files: `Dockerfile`, `docker-compose.yml`, `.github/workflows/docker.yml`.

---

## 8. Client/User UI

A separate application for listeners (not admins).

- Discovers stations via WebFinger
- Renders the HLS stream in-browser
- Displays station metadata (`isLive`, listener count, station name)
- This is a separate deliverable from the admin UI

---

## ✅ 9. Announce Activity (Go-Live Notifications)

**Done.** When a station transitions from offline to live (first segment received after a period of inactivity), the server publishes an `Announce` activity to all followers' inboxes.

- Transition detected in `internal/ingest/handler.go`: `!wasLive && store.IsLive(username)` after `AcceptSegment`
- `internal/announce/` package: `Announcer.NotifyGoLive(username)` fans out to all followers via `inbox.SendActivity`
- `activity.Announce` struct added to `internal/activity/activity.go`
- `inbox.SendActivity` exported (was `sendActivity`) for use outside the inbox package
- Fan-out is fire-and-forget (goroutine); does not block the ingest HTTP response

Mastodon/Pleroma users who follow a station receive a notification the moment a broadcast starts.

---

## 10. HTTP Signature Verification on Inbox

The inbox currently accepts any POST without verifying the sender's identity. A malicious actor could send arbitrary `Follow` or `ProofOfListen` activities.

- Implement ActivityPub HTTP Signature verification (`Signature` header) on all inbox requests
- Fetch the sender's actor document to retrieve their public key, then verify the request signature
- Cache fetched public keys with a short TTL to avoid per-request fetches
- Return `401 Unauthorized` for requests with missing or invalid signatures
- This is required for production federation with the broader Fediverse

---

## ✅ 11. Persistent Follower Store

**Done.** The follower store is backed by SQLite (GORM) and survives server restarts.

- `internal/inbox/gorm_store.go`: `GORMStore` implementing the `Store` interface; `FollowerRecord` GORM model with a composite unique index on `(station_username, actor_url)` preventing duplicate follows
- `Store` interface extracted in `internal/inbox/store.go`; `MemoryStore` retained for tests
- `config.DB()` exposes the shared GORM connection; `FollowerRecord` is auto-migrated on startup
- Schema: `(id, station_username, actor_url, inbox_url, created_at)`

---

## 12. Allowlist Relay Policy

The `relay_policy: allowlist` config value is defined but not enforced — it currently behaves the same as `open`. 

- Add an `allowlist` section per station in `config.yaml` (array of allowed actor URLs or domains)
- In the inbox `Follow` handler, when `relay_policy == "allowlist"`, check the actor URL against the allowlist before accepting
- Return a `Reject` activity if the actor is not on the list

---

## 13. Defederation Controls

The protocol spec (`docs/core.md`) describes defederation — admins muting or blocking specific federated streams. Not yet implemented.

- Admin API endpoints: `POST /admin/stations/{username}/block` and `/unblock` (body: `{"actor_url":"..."}`)
- Block list stored alongside the follower store
- Relay poller: before storing a segment, check if the source is blocked
- Inbox: reject Follow activities from blocked actors

---

## ✅ 14. Broadcaster Registration

**Done.** Self-service broadcaster registration is now supported via the `registration` config field and a new `POST /register` public endpoint.

- **Registration policy** (`config.yaml`): `open` (anyone can register immediately), `approval` (admin must approve), or `disabled` (default; only admins can create stations)
- **`POST /register`**: accepts `username`, `display_name`, optional `summary`; creates a station + RSA keypair immediately (`open`) or creates a pending request (`approval`); returns 403 if disabled
- **Admin review endpoints**: `GET /admin/registrations?status=pending|approved|rejected|all`, `POST /admin/registrations/{id}/approve`, `POST /admin/registrations/{id}/reject`
- **`internal/registration/` package**: `RegistrationRecord` GORM model, `GORMStore` (SQLite-backed), `MemoryStore` (for tests), `RegisterHandler`, `CreateStation` helper shared between self-service and admin approve flows
- Pending registration records are persisted in the existing SQLite database alongside follower/allowlist/block records

---

## 15. Hybrid HLS + P2P (Future)

An optional peer-to-peer segment distribution layer that reduces origin/relay bandwidth for large audiences while preserving the signed-segment trust model and licensing compliance.

See [`docs/p2p-hybrid.md`](./p2p-hybrid.md) for the full design, including:

- Tracker WebSocket endpoint for peer discovery and territory token issuance
- Server-issued territory tokens that enforce `licenseTerritory` in the P2P swarm
- Direct client `ProofOfListen` heartbeats for accurate ATH (Aggregate Tuning Hours) reporting
- Why RSA-signed segments make P2P safer than typical CDN swarming

**Prerequisites:** Steps 8–14 should be complete before starting P2P work. The tracker WebSocket is the natural first milestone.

---

## Notes

- **FFmpeg dependency**: FFmpeg is bundled in the Docker image (`alpine:3.21` runtime stage) so the "Start Ingest" button in the admin UI can spawn `bin/broadcast.sh` inside the container. For deployments outside Docker, FFmpeg must still be installed on whatever machine runs `bin/broadcast.sh`. The `ffplay` command (used for dev-only local stream monitoring) is a separate concern and is not included in the image.
- **openwaves:// URI scheme**: Mentioned in `docs/core.md` as a deep-link format for client apps. Relevant once the client/user UI is being built.
- **HTTPS**: Production deployments should run behind a reverse proxy (nginx, Caddy) that terminates TLS. The server itself uses `scheme: https` in config to generate correct actor URLs without needing to handle TLS directly.
