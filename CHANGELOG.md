# Changelog

All notable changes to this module are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/).

The version string lives in `bigdatacloud.Version`. The module path is unchanged.
The release tag for 0.2.0 is `v0.2.0` and is not created by this change.

## [0.2.0] - 2026-12-08

### Added

- `GetAddressSpaceStatsIpv4` for `/data/address-space-stats-ipv4`.
- Every documented response field, including nested objects. Booleans, numbers, and strings are pointers, so a missing value stays nil.
- `BigCount` for `totalAddresses`, `totalAnnounced`, and `size`, so an IPv6 count above 64 bits is kept exactly.
- `Raw` and `Extra` on each object, so unknown fields are kept, including fields added later.
- `Client.Request` for any path under `/data/`.
- Optional parameters that were missing: `utcReference`, `peersCap`, `sort`, `order`, `bogonsOnly`, `depthLimit`, `subnetsBatchSize`, `subnetsOffset`, and `localityLanguage` on the calls that accept it.
- Typed errors: `Configuration`, `InvalidKey`, `QuotaExceeded`, `AccessDenied`, `NotFound`, `InvalidRequest`, `Server`, and `Network`, with sentinels for `errors.Is`.
- Retries for network errors and HTTP 500, 502, 503, and 504, with exponential backoff and jitter. `WithBaseURL`, `WithTimeout`, `WithMaxRetries`, and `WithHTTPClient`.
- Client-side checks for latitude, longitude, empty required strings, and `batchSize` limits.
- Mocked tests for all 26 endpoints, plus live tests that run only when `BIGDATACLOUD_API_KEY` is set.
- GitHub Actions CI, Dependabot, and a release workflow gated by the `release` environment.
- Sample calls for all 26 methods.

### Changed

- The API key is sent in the `x-bdc-key` header. The `User-Agent` is `bigdatacloud-go/0.2.0`.
- Optional parameters are omitted unless the caller sets them. `GetReceivingFrom` and `GetTransitTo` still send `batchSize` (default 10) and `offset` (default 0).
- Calls that gained options now take an options struct: `Get`, `GetFull`, `GetWithConfidenceArea`, `GetCountryInfo`, `GetReceivingFrom`, `GetTransitTo`, `GetTorExitNodes`, `ValidatePhone`, `ReverseGeocode`, `ReverseGeocodeWithTimezone`, and `GetTimezoneByLocation`.
- `ValidatePhoneByIp` treats `ip` as optional. Omitting it lets the server use the caller address. Pass the end user's address when the call is made from your server.
- Supported Go versions are 1.26 and 1.27, the releases still receiving security fixes.
- The unreleased `0.1.1` constant is replaced by `0.2.0`.
- HTTP 403 is `QuotaExceeded` only when the description contains both "monthly" and "reached". The generic "access denied or your quota limit has been exceeded" sentence is `InvalidKey`. Any other 403 is `AccessDenied`.
- HTTP 401 is `InvalidRequest`. The API does not send 401; bad input comes back as HTTP 400.
- A response that is not valid JSON is `Server`, returned as `*APIError`.
- `Close` closes idle connections on the transport the client created.

### Deprecated

These names still compile and call the canonical method. Each one carries a `Deprecated:` comment.

- `GetCountryByIP` — use `GetCountryByIp`.
- `GetNetworkByIP` — use `GetNetworkByIp`.
- `GetTimezoneByIP` — use `GetTimezoneByIp`.
- `GetTimezoneByIANAID` — use `GetTimezoneByIanaId`.
- `GetASNInfo` — use `GetAsnInfo`.
- `GetASNInfoFull` — use `GetAsnInfoFull`.
- `GetBGPPrefixes` — use `GetBgpPrefixes`.
- `GetNetworksByCIDR` — use `GetNetworksByCidr`.
- `GetASNRankList` — use `GetAsnRankList`.
- `ValidatePhoneByIP` — use `ValidatePhoneByIp`. This alias still rejects an empty IP.
- `CountryInfo` — use `Country`.
- `TimezoneResponse` — use `TimeZone`.
- `IpGeolocationWithConfidenceAreaResponse` — use `IpGeolocationWithConfidenceResponse`.
- `AsnPeersResponse` — use `AsnReceivingFromResponse`.
- `BGPPrefix` — use `Prefix`.
- `TorExitNode` — use `TorNode`.
- `PhoneValidationByIPResponse` — use `PhoneValidationResponse`.

### Removed

- `GetAllCountries` and `/data/countries`. There is no alias. The endpoint is not part of the public API.
- `Client.IPGeolocation` and `IPGeolocationAPI`. Use `IpGeolocation` and `IpGeolocationAPI`.
- Typed fields that are not in the public API: `isKnownAsDatacenter`, `isKnownAsBot`, and `isBlacklistedAaTools`. If a response ever contains them, they remain available on `Extra`.
- The README claim that this module offers a GraphQL client. It does not.
- The helper type `LatLng`, which was not part of a response.

### Fixed

- Response models now include the documented fields that 0.1.x dropped, including `hazardReport.isAnycast` as a nullable boolean.
- A missing boolean is no longer decoded as false, a missing number is no longer decoded as 0, and a JSON null string is no longer decoded as "".
- IPv6 `totalAddresses`, `totalAnnounced`, and `size` values above 64 bits decode exactly instead of failing.

### Security

- The API key is no longer sent as a query parameter. Error text and response bodies echoed by the client are redacted to at most the first four characters of the key.
- Network error text no longer includes the request query string.

## [0.1.0] - 2026-04-11

### Added

- Initial typed client for IP geolocation, reverse geocoding, verification, and network engineering.
- `SplitIntoPolygons` and `IsMultiPolygon`.
- `NewClientFromEnvironment`.
- `APIError` with status code and body.
