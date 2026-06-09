# OpenWaves Governance

OpenWaves is an open protocol for federated, radio-style live audio broadcasting built on
ActivityPub/Fediverse infrastructure, together with a reference implementation of that protocol.
This document states the principles that govern the protocol and the reference implementation.
Where the two could conflict, protocol correctness wins.

## Principles

### I. Stream Integrity & Authenticity (non-negotiable)

Audio that reaches a listener MUST be provably the audio the source published, unaltered.

- Every media segment MUST be cryptographically signed by the source station's private key and
  be verifiable end-to-end (RSA-PKCS1v15/SHA-256 in the reference implementation). Signatures
  are served alongside segments and never stripped.
- Relays are passive carriers. A relay MUST NOT re-encode, transcode, inject advertising,
  splice, or otherwise alter segment bytes. Any mutation that breaks client-side signature
  verification is a protocol violation.
- A `TerminateStream` activity from the source MUST cause relays to purge buffered segments
  within 5 seconds and propagate the signal downstream.

### II. Federation & Interoperability (non-negotiable)

OpenWaves is a network of independent nodes, not a single-vendor product.

- The protocol is built on open, published standards: ActivityPub, WebFinger, JSON-LD, and HLS.
  Implementations MUST interoperate with any other conformant implementation.
- Identifiers and actor URLs MUST be canonical and derived from the node's configured base
  identity, never from request-time host headers, so federation survives reverse proxies.
- No proprietary or closed extension may fragment the network. Extensions MUST be expressed in
  the shared JSON-LD context and degrade gracefully for nodes that do not understand them.
- Relays MUST enforce `licenseTerritory` before accepting or re-hosting a stream; the special
  value `["*"]` means worldwide.

### III. Listener Privacy by Minimization (non-negotiable)

OpenWaves collects the least listener data the system can function on; the binding constraint is
purpose limitation, not zero collection.

- Relay heartbeats (proof-of-listen) report aggregate counts only (`relayId`, `streamId`,
  `listenerCount`, `timestamp`, `signature`) and MUST NOT carry per-listener identifiers.
- Where individual-level data (e.g., IP, device fingerprint) is genuinely required to satisfy
  music licensing or royalty-reporting obligations, it MAY be collected only to the minimum
  extent required for that purpose, scoped strictly to it.
- Listener data MUST NOT be used for advertising, behavioral profiling, resale, or any secondary
  purpose. Retention MUST be bounded to what the reporting obligation requires and disclosed.

### IV. Self-Hostable & Minimal

Anyone MUST be able to run an OpenWaves node without permission from, or dependency on, a central
party.

- The reference server ships as a single self-contained binary with assets embedded; running a
  node MUST NOT require a mandatory third-party or cloud service.
- Dependencies are kept minimal and justified, defended against the simpler self-contained
  alternative.
- Operators retain sovereignty over their node, their keys, and their data.

### V. Open Standard & Open Source

The protocol and its reference implementation are public goods.

- The protocol specification and the reference implementation are developed in the open.
- The reference implementation is licensed under AGPL-3.0; modifications offered as a network
  service MUST make their source available under the same terms.
- Independent implementations are first-class citizens. The reference code is canonical for
  resolving ambiguity but holds no special privileges on the network over any other conformant
  node.

### VI. Protocol Versioning & Compatibility

Independent implementations can only coexist if compatibility is a contract, not an accident.

- The protocol is versioned with semantic versioning (MAJOR.MINOR.PATCH). Wire-visible,
  backward-incompatible changes require a MAJOR bump.
- Within a MAJOR version, nodes MUST remain backward compatible; a newer node MUST still
  interoperate with older conformant peers.
- Breaking changes MUST ship with a documented migration path and a deprecation window; silent
  breaking changes to shared schemas, signatures, or activities are prohibited.

### VII. Tested & Observable Reference Implementation

The reference implementation must be trustworthy enough to be the thing others measure against.

- Every feature ships with tests. Protocol-observable behavior — signing/verification,
  federation (ActivityPub/WebFinger), HLS serving, territory enforcement, and the privacy paths
  — MUST have unit and integration coverage. Strict test-first/TDD is encouraged but not
  mandated; merging untested protocol surfaces is not acceptable.
- The server MUST emit structured logs sufficient for a relay operator to diagnose federation,
  ingest, and termination behavior without attaching a debugger.

## Security & Conformance

- Segment signing uses RSA-PKCS1v15 with SHA-256 in the reference implementation. Station key
  pairs (RSA-2048) are generated and persisted per node; private keys never leave the node.
- Every conformant node MUST satisfy all of: passive relaying (no re-encode/transcode/ad
  injection/alteration); `TerminateStream` purge within 5 seconds and downstream propagation;
  proof-of-listen heartbeats every 30 seconds with aggregate counts only; and `licenseTerritory`
  checked before accepting or re-hosting any stream.

## Decision-Making

- A change is protocol-affecting if it alters wire formats, shared schemas/contexts, signatures,
  activities, or any binding rule above; otherwise it is implementation-only.
- All changes land via pull request. Implementation-only changes require passing tests and
  review. Protocol-affecting changes additionally require explicit justification of compatibility
  impact and a migration note when behavior changes.
- While OpenWaves is a young single-maintainer project, the project maintainer holds final
  authority over changes. As the project matures and gains independent implementations,
  protocol-affecting changes will move to a formal written RFC/proposal process, and this section
  will be amended to reflect that.

## Amendments

Changes to these principles require a documented rationale and follow semantic versioning:
MAJOR for backward-incompatible removals or redefinitions, MINOR for a new principle or
materially expanded guidance, PATCH for clarifications.

**Version**: 1.1.0 | **Ratified**: 2026-06-09 | **Last Amended**: 2026-06-09
