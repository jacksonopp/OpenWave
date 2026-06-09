# OpenWaves Changelog

## 0.1.0 (2026-06-09)

Initial versioned release. Protocol version `0.1.0` is pre-1.0; wire format may
change between minor versions. Compatibility guarantees firm up at 1.0.0.

### Breaking changes

#### Territory enforcement is now fail-closed (Principle II)

Sources that omit `licenseTerritory` — or supply an empty list — are now **rejected**
by relays. Previously an absent field was treated as "allow all".

**Migration**: sources that were relayable worldwide without an explicit declaration
must add `"licenseTerritory": ["*"]` to their station actor document to remain
re-hostable after this release.

### Protocol changes

- Relay heartbeat (`ProofOfListen`) carries only aggregate `listenerCount`; no
  per-listener identifiers are present on the wire (Principle III).
- `TerminateStream` propagation is now bounded to 5 seconds; a source can always pull
  its stream off the network within that window regardless of relay reachability
  (Principle I).
