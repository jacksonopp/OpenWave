# OpenWaves Privacy Policy for Operators and Listeners

## Principle

OpenWaves collects the least listener data the system can function on. The
non-negotiable constraint is **purpose limitation**, not zero collection.

## Proof-of-listen path (aggregate only)

Relay heartbeats (`ProofOfListen`) report aggregate counts only:

- `relayId` — URL of the relay station (not a listener identifier)
- `streamId` — URL of the source stream (not a listener identifier)
- `listenerCount` — number of unique active listeners in the last 35 s (aggregate)
- `timestamp` — RFC 3339 timestamp
- `signature` — RSA-PKCS1v15/SHA-256 signature over the above

**No per-listener identifier is ever present on the heartbeat wire.**

## Licensing/reporting path (individual data, purpose-limited)

To derive the aggregate `listenerCount`, the relay HLS segment store tracks
unique client IP addresses that fetched the live manifest within the last 35
seconds (`listenerWindow`). This is the **only** place where individual listener
data is collected.

| Property | Value |
|----------|-------|
| Data collected | Client IP address (from manifest `GET` requests) |
| Purpose | Counting unique active listeners for aggregate heartbeat |
| Retention | In-memory only; automatically purged after 35 s of inactivity |
| Persistence | Never written to disk or any external store |
| Export | Never exported per-listener; only the count is transmitted |
| Logging | IPs are never written to log output |
| Secondary use | Prohibited — no advertising, profiling, resale, or analytics |

This collection is disclosed here in accordance with Principle III of the
OpenWaves Constitution.

## Operator responsibilities

Operators running an OpenWaves node MUST disclose this collection policy to
their listeners. The relevant data is: IP addresses are collected transiently
(≤35 s) for the purpose of listener count reporting to source stations.
