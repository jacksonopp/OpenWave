# OpenWaves Codebase Guide

OpenWaves is a decentralized live audio protocol built on ActivityPub/Fediverse infrastructure. It enables federated radio-style broadcasting where relay servers can re-host HLS streams from source servers, forming a "bucket brigade" for bandwidth distribution.

Protocol version: **0.1.0** (pre-1.0; wire format may change between minor versions).

## Build & Test

```bash
# Build — default links SQLite only (no external DB driver)
go build ./...

# Build with optional Postgres driver
go build -tags ow_postgres ./...

# Run all tests
go test ./...

# Run tests in a specific package
go test ./internal/webfinger/...

# Run a single test
go test ./internal/webfinger/... -run TestWebFingerValidStation

# Run the server (uses config.yaml by default)
go run ./cmd/server

# Override config path or port
CONFIG_PATH=./config.yaml PORT=8080 go run ./cmd/server
```

## Architecture

The server is a single binary (`cmd/server/main.go`) that wires together internal packages and serves HTTP via Gorilla Mux:

```
cmd/server/main.go          — entry point, route registration, config + keystore loading
cmd/relay/main.go           — relay node; env-var-only config, no config.yaml required
cmd/tui/main.go             — terminal UI for operating a station
internal/actor/             — Station struct + JSON-LD context (ActivityPub actor model)
internal/config/            — YAML config loading, station registry, registration policy
internal/db/                — database abstraction; SQLite always linked, external drivers optional via build tags
internal/webfinger/         — /.well-known/webfinger handler
internal/keystore/          — RSA-2048 key pair generation + persistence (keys/ dir)
internal/hls/               — segment store, manifest builder, signer, HTTP handlers
internal/ingest/            — SegmentIngestor (broadcaster POSTs each .ts segment → server signs + stores)
internal/inbox/             — ActivityPub inbox: Follow/Accept/Reject, ProofOfListen, TerminateStream
internal/relay/             — relay session manager, HLS poller, heartbeat sender
internal/admin/             — admin API handlers (start/stop relay, stream control, territory enforcement)
internal/announce/          — Announce fan-out on station go-live
internal/logstream/         — slog handler + SSE ring buffer for streaming logs to admin UI
internal/version/           — version.ProtocolVersion constant ("0.1.0")
static/                     — embeds static/ns/openwaves.jsonld into the binary
ui/                         — React + Vite admin SPA (embedded at /admin/ui/)
```

**Request flow**: All actor URLs are canonical and built from `cfg.BaseURL()` (derived from `config.yaml`'s `domain` + `scheme`), never from `r.Host`. This ensures URLs survive reverse proxy setups.

**Station registry**: Stations are defined in `config.yaml`. At runtime, `cfg.Registry()` returns a `map[string]StationConfig`. The server's `registration` field controls behavior for unknown usernames: `admin_only` → 404, `open` → generate a stub actor.

**Database**: `internal/db` uses a registration pattern — `db.Open(driver, dsn)` dispatches to a driver registered via `init()`. SQLite (`glebarez/sqlite`, pure-Go) is always compiled in. External drivers (Postgres, MySQL, SQL Server) are behind build tags `ow_postgres`, `ow_mysql`, `ow_sqlserver` respectively, so the default binary links only SQLite.

**Structured logging**: All packages use `log/slog`. Entry points call `slog.SetDefault(logstream.DefaultLogger(logStream))` so every `slog.*` call fans out to stderr and the admin UI's live log stream simultaneously.

**Key lifecycle**: On startup, `loadKeys(cfg)` calls `keystore.LoadOrGenerate` for each admin station. Keys are persisted to `keys/<username>.pem` (private) and `keys/<username>.pub.pem` (public). The public key PEM is injected into the Station actor's `publicKey.publicKeyPem` field.

**Live status**: The Station actor's `isLive` and `broadcastStatus` fields are derived at request time from `store.Segments(username)`. No separate state tracking needed.

**HTTP routes**:
- `GET /stations/{username}` — ActivityPub Station actor (`application/activity+json`); includes `protocolVersion` and `OpenWaves-Protocol-Version` response header
- `GET /.well-known/webfinger?resource=acct:username@domain` — WebFinger JRD
- `GET /ns/openwaves` — JSON-LD context document
- `POST /stations/{username}/ingest/{filename}` — broadcaster POSTs a single `.ts` segment; server signs + stores it
- `POST /stations/{username}/inbox` — ActivityPub inbox (Follow, ProofOfListen, TerminateStream)
- `GET /stations/{username}/hls/stream.m3u8` — live HLS playlist
- `GET /stations/{username}/hls/{segment}` — `.ts` segment bytes
- `GET /stations/{username}/hls/{segment}.sig` — RSA signature sidecar

## Key Conventions

**JSON-LD context**: The `Context` variable in `internal/actor/station.go` is `[]interface{}` — not a struct or `[]string`. This is intentional: ActivityPub contexts are a mixed array of strings and objects.

**Typed string constants**: `BroadcastStatus` and `RelayPolicy` are typed `string` aliases with defined constants in `internal/actor/constants.go`. Use these constants (`actor.OFFLINE`, `actor.LIVE`, `actor.OPEN`, etc.) rather than raw strings.

**HLS segment signing**: Each `.ts` segment is signed with RSA-PKCS1v15/SHA-256 using the station's private key. The signature is served as a sidecar at `{segment}.sig`. Use `hls.Sign(priv, data)` and `hls.Verify(pubPEM, data, sig)` — do not re-implement signing logic.

**`licenseTerritory`**: An array of ISO 3166-1 alpha-2 country codes. The special value `["*"]` means worldwide. Absent or empty territory is **rejected** (fail-closed, Principle II). Relay servers enforce this before accepting any stream.

**TerminateStream propagation**: `inbox.TerminateStationBounded` purges the HLS store synchronously (immediate), then propagates `TerminateStream` to followers with a 5-second deadline. The operation always completes within the deadline regardless of follower reachability (Principle I / SC-004).

**Heartbeat privacy**: `ProofOfListen` carries only aggregate `listenerCount`. Listener IPs are held in-memory for ≤35 seconds solely to compute the aggregate count and are never persisted, exported per-listener, or logged (Principle III / SC-006).

**Build-tag DB drivers**: External DB drivers register themselves via `init()` in `internal/db/db_{driver}.go` files. To add a new driver: create `db_{name}.go` with `//go:build ow_{name}`, implement `gorm.Open(...)`, and call `db.Register("{name}", opener)` from `init()`.

**Handler factory pattern**: All handlers use `func Handler(...) http.HandlerFunc`. New routes must be implemented as factory functions in their own package under `internal/`.

## Protocol Rules (Non-Negotiable)

- **Segment integrity**: Every `.ts` segment must be signed by the source and verified by relays before re-serving. Unsigned or tamper-detected segments are dropped.
- **Termination signal**: A `TerminateStream` activity from the source requires relays to purge buffered segments immediately and propagate the signal; entire operation completes within 5 seconds.
- **Listener privacy**: No per-listener identifiers on the wire. Heartbeats carry only aggregate counts.
- **Territory enforcement**: Relays must check `licenseTerritory` before accepting a stream. Absent or empty territory is a hard reject.
- **Passive device**: Relays must not re-encode, transcode, inject ads, or alter segment content. This would break cryptographic signature verification.
