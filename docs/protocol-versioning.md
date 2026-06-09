# OpenWaves Protocol Versioning

Protocol version: `0.1.0`

## Pre-1.0 stability contract

OpenWaves is currently **pre-1.0**. During this phase:

- Wire format, field names, and activity types may change between minor versions.
- Breaking changes are documented in `CHANGELOG.md` under the corresponding version.
- No formal deprecation period is required before removing or renaming a wire field.

Compatibility guarantees firm up at `1.0.0`.

## How version is communicated

- **Actor document**: the `protocolVersion` field on every Station actor JSON-LD document
  carries the implementing node's protocol version string.
- **HTTP header**: every response from an OpenWaves server includes
  `OpenWaves-Protocol-Version: <version>` so clients can check version without
  fetching the full actor document.

## Version negotiation

Peers should read the `protocolVersion` field from actor documents before assuming
wire compatibility. A relay receiving an actor with an unknown major version should
log a warning and decline to relay rather than silently misinterpret fields.

## Changelog references

See `docs/CHANGELOG.md` for the full list of wire changes per release.
