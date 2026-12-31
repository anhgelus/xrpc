# Changelog

## v0.7.0

Breaking change:
- switch to `encoding/json/v2`
- remove `MapMarshaler` (can be replaced with `json.Marshaler`)
- minimum Go version is `v1.27.0`
- `(atproto.NSIDBuilder).Build` now returns an error

New features:
- `(atproto.NSIDBuilder).MustBuild` has the `Build` old behavior

## v0.6.0

Breaking change:
- low-level XRPC API indicates if the bytes are encoded with CBOR instead of JSON
- `Marshal` now takes a second argument indicating if it must be marshaled into a CBOR instead
- minimum Go version is `v1.26.0`

New features:
- `Is` method for `atproto.DID`
- `jetstream.ErrInvalidEvent` to use when the `jetstream.Event` is invalid
- compress by default a `jetstream.Feed`
- `Nullable[T]` represents a type that can be null or absent
- support roundtripper middlewares for clients
- `Unmarshal` is a helper wrapping `json.Unmarshal` and `cbor.Unmarshal`
- support custom DID PLC directories

Fixes:
- client connected to a relay was expecting JSON instead of CBOR
- trying to decompress event when using an uncompressed jetstream

## v0.5.0

New features:
- CBOR in `atproto/cbor`
- Jetstream in `jetstream`

## v0.4.0

Breaking change:
- rename `atproto.ErrInvalid...` into `atproto.ErrNot...`

New features:
- simplify errors handling

## v0.3.0

Breaking change:
- remove `atproto.Handle.DID()`, `atproto.Handle.PDS()` and `atproto.DID.PDS()`: use `atproto.Directory` and `atproto.DIDDocument` instead

New features:
- client to communicate with a relay instead of a PDS

Fix:
- invalid error set in lookupHandle

## v0.2.0 - Blob supports

New features:
- upload blobs
- compat with generated lexicons from Indigo
- admin auth
- create invite code
- specify user agent in client

Fix:
- get return nil in value

## v0.1.0 - First release

First release of XRPC!

Includes:
- ATProto primitives (lexicon-agnostic) in package `atproto`
- XRPC client definition in package `xrpc` (root)
- Record definition in package `xrpc` (root)
- Common functions `com.atproto.repo.*` in package `xrpc` (root)
- JWT Auth functions in package `server`
