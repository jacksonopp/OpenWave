# OpenWaves: Hybrid HLS + P2P Architecture

This document describes the design for an optional peer-to-peer (P2P) segment distribution layer that can be layered on top of the existing HLS + relay architecture. The core protocol — signed segments, ActivityPub federation, relay bucket brigade — remains unchanged. P2P is an optimization for bandwidth cost and scale, not a replacement for any existing component.

---

## Design Principle: Separate the Data Plane from the Control Plane

The key architectural decision is that **P2P handles only segment bytes (data plane)**. All authorization, listener counting, and territory enforcement remain on the origin server (control plane). A client cannot participate in segment swarming unless the server has explicitly authorized it.

```
Origin server (control plane)
  ├── Segment signing — unchanged
  ├── Territory token issuance — on tracker WebSocket connect
  ├── Tracker WebSocket — peer discovery + listener count
  └── Heartbeat aggregation — direct from all end clients

P2P mesh (data plane, browsers only)
  ├── Segment bytes only — no auth logic, no counting
  └── Territory token exchange — required before accepting any segment from a peer
```

This mirrors how Peer5 and Streamroot sell enterprise P2P to broadcasters: P2P is CDN offload; analytics and compliance stay server-side.

---

## Why Signed Segments Are a P2P Advantage

In most CDN/P2P hybrids, clients must trust peers blindly. In OpenWaves, every `.ts` segment is signed with RSA-PKCS1v15/SHA-256 by the origin broadcaster's private key. A client can independently verify a segment's authenticity against the station's `publicKey.publicKeyPem` (from the actor JSON-LD) regardless of which peer delivered the bytes. Poisoned or tampered segments fail verification before playback — the swarm cannot be used to inject malicious audio.

---

## Territory Enforcement in P2P

### The Problem

A server can enforce `licenseTerritory` via IP geolocation at the HTTP level. In pure P2P, a peer in an authorized territory can forward segments to a peer in an unauthorized territory. The server never sees that second hop.

### Solution: Server-Issued Territory Tokens

When a client connects to the tracker WebSocket to join the P2P swarm for a station:

1. The server checks the client's IP against the station's `licenseTerritory`.
2. If authorized, the server issues a short-lived signed territory token (JWT or similar):
   ```json
   {
     "station": "morning-vibes@radio.example.com",
     "territory": "US",
     "clientId": "<ephemeral peer ID>",
     "exp": 1715000000
   }
   ```
   Signed with the station's RSA private key.
3. Clients **must present a valid territory token** before another peer will accept segment transfers from them.
4. Tokens expire in ~5 minutes and are refreshed via the tracker WebSocket while the client remains connected.

A client that loses its tracker connection (and thus cannot refresh tokens) will be refused by peers once the token expires, falling back to direct server fetches. This also serves as a natural mechanism to purge disconnected clients from the swarm.

**Note on VPNs:** IP-based territory enforcement is inherently best-effort (VPNs can circumvent it). This is equally true of server-based HLS. Licensing bodies such as SoundExchange and PPL generally accept IP geolocation with token-based attestation as "reasonable measures" for territory compliance rather than requiring technical perfection.

---

## Proof-of-Listen / Listener Counting in P2P

### The Problem

The current relay `ProofOfListen` heartbeat model reports aggregate listener counts. In a P2P mesh, a super-peer serving 10 other clients still only shows as one listener to the server, causing severe undercounting. Accurate counts are required for DMCA/SoundExchange ATH (Aggregate Tuning Hours) royalty reporting.

### Solution: Two Complementary Mechanisms

**1. Tracker-side connection counting (primary)**

The P2P tracker WebSocket runs entirely on the origin server. Every listener — whether fetching segments from the server directly, from a relay, or from a peer — holds an open WebSocket connection to the tracker to participate in peer discovery. The server therefore sees an exact count of unique active listeners at all times. This is more reliable than relay-reported counts, which are already self-reported estimates subject to relay implementation quality.

**2. Direct heartbeats from end clients (secondary, for cross-server aggregation)**

P2P segment delivery is opaque to the origin server, but the `ProofOfListen` heartbeat protocol runs directly from each end client to the origin server — never peer-to-peer. Each client sends a heartbeat with `listenerCount: 1` (itself) every 30 seconds. The server aggregates these independently of the tracker count, providing a cross-check and supporting scenarios where a client is behind a relay but still direct-heartbeating the origin.

This combination gives the origin server two independent listener count signals, both more accurate than the current relay-aggregate-only model.

---

## Client Requirements

A hybrid P2P deployment requires a first-party or P2P-capable client player. A plain HLS player (VLC, ffplay, Safari's native HLS) can still connect to the origin directly — it simply won't participate in the P2P swarm. P2P is a progressive enhancement: clients that support it offload bandwidth; clients that don't get the same stream via normal HLS.

The recommended client approach is a custom hls.js segment loader (similar to [p2p-media-loader](https://github.com/Novage/p2p-media-loader)) that:

- Opens a WebSocket to the station's tracker endpoint on play
- Receives territory token and peer list
- Attempts to fetch recent segments from peers first, falls back to origin if unavailable
- Verifies the RSA signature on every segment before passing to the decoder, regardless of source
- Sends direct `ProofOfListen` heartbeats to the origin server

---

## New Protocol Endpoints (Future)

| Endpoint | Method | Description |
|---|---|---|
| `/stations/{username}/tracker` | `WebSocket` | P2P tracker: territory token issuance, peer list, listener counting |
| `/stations/{username}/tracker/count` | `GET` | Real-time listener count from tracker (for admin UI) |

The tracker WebSocket can reuse the station's existing RSA keypair for signing territory tokens — no new key infrastructure required.

---

## Impact on Existing Protocol Components

| Component | Impact |
|---|---|
| Segment signing (RSA) | ✅ Unchanged — actually more important in P2P |
| ActivityPub federation / Announce | ✅ Unchanged |
| Relay bucket brigade | ✅ Unchanged — relays and P2P coexist at different layers |
| `licenseTerritory` enforcement | ⚠️ Enforced via territory tokens on the tracker — not in the HLS manifest itself |
| `TerminateStream` | ⚠️ Server purges relay/server copies reliably; client caches are best-effort (tokens expire naturally) |
| `ProofOfListen` heartbeats | ✅ Enhanced — tracker-side counting supplements relay-reported counts |
| Defederation / block lists | ✅ Unchanged — applied at relay and inbox level |

---

## Implementation Roadmap

P2P is a significant scope addition and should be built after the core protocol features (Steps 8–14) are complete. Suggested phasing:

1. **Tracker WebSocket skeleton** — peer discovery only, no territory tokens yet; validates the architecture end-to-end
2. **Territory token issuance** — adds licensing compliance before public rollout
3. **P2P segment loader** — client-side hls.js plugin; can be shipped independently of server changes
4. **Direct client heartbeats** — small addition to the client library; enables accurate ATH reporting
