# Changelog

All notable changes to this module are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/).

The version string lives in `bigdatacloud.Version`. The module path is unchanged.
The release tag for 0.2.0 is `v0.2.0` and is not created by this change.

## [0.2.0] - 2026-12-08

### Added

- `GetAddressSpaceStatsIpv4` for `/data/address-space-stats-ipv4`.
- Every documented response field, including nested objects.
- `BigCount` for `totalAddresses`, `totalAnnounced`, and `size`, so an IPv6 count above 64 bits is kept exactly.
- `Raw` on each top-level response, and `Extra()` for unknown top-level keys.
- Optional parameters that were missing: `utcReference`, `peersCap`, `sort`, `order`, `bogonsOnly`, `depthLimit`, `subnetsBatchSize`, `subnetsOffset`, and `localityLanguage` on the calls that accept it.
- Typed errors: `Configuration`, `InvalidKey`, `QuotaExceeded`, `AccessDenied`, `NotFound`, `InvalidRequest`, `Server`, and `Network`, with sentinels for `errors.Is`.
- Retries for network errors and any HTTP 5xx, with exponential backoff, jitter, and a 2 second cap. `WithBaseURL`, `WithTimeout`, `WithMaxRetries`, and `WithHTTPClient`.
- Client-side checks for latitude, longitude, non-finite coordinates, empty required strings, `batchSize` limits, and `depthLimit`.
- Mocked tests for all 26 endpoints, plus live tests that run only when `BIGDATACLOUD_API_KEY` is set and `BIGDATACLOUD_LIVE=1`.
- GitHub Actions CI, Dependabot, and a release workflow gated by the `release` environment.
- Sample calls for all 26 methods.

### Changed

- The API key is sent in the `x-bdc-key` header. The `User-Agent` is `bigdatacloud-go/0.2.0`.
- Optional parameters are omitted unless the caller sets them. `GetReceivingFrom` and `GetTransitTo` still send `batchSize` (default 10) and `offset` (default 0).
- Calls that gained options now take an options struct: `Get`, `GetFull`, `GetWithConfidenceArea`, `GetCountryInfo`, `GetReceivingFrom`, `GetTransitTo`, `GetTorExitNodes`, `ValidatePhone`, `ReverseGeocode`, `ReverseGeocodeWithTimezone`, and `GetTimezoneByLocation`.
- `ValidatePhoneByIp` treats `ip` as optional. Omitting it lets the server use the caller address. Pass the end user's address when the call is made from your server.
- The sample phone number is `+61491570006` with country code `au`. It is an ACMA fictional mobile reserved for creative works. The country-info sample stays `AU`.
- CI runs on Go 1.26 and 1.27.
- The `0.1.1` constant is replaced by `0.2.0`.
- HTTP 403 is `QuotaExceeded` only when the description contains both "monthly" and "reached". The generic access-denied sentence ("access denied or your quota limit has been exceeded", or the same sentence without "been") is `InvalidKey`. Any other 403 is `AccessDenied`.
- HTTP 401 is `InvalidRequest`. The API does not send 401; bad input comes back as HTTP 400.
- An empty, null, or non-JSON 2xx body is `Server`, returned as `*APIError`. A failed call returns a nil result.
- `Close` closes idle connections on a transport this client created. It does not use the process-wide default transport.
- Redirects are not followed. A 3xx response is `Server` with the description "unexpected redirect" and is not retried.

### Breaking

- Booleans, numbers, and strings on response objects are pointers. A missing or JSON null value stays nil. It does not become false, 0, or "".
- Removed `Client.Request`. The module covers exactly the 26 public endpoints.
- `AsnRankEntry` is removed, with no alias.
- `TotalIPv4Addresses`, `TotalIPv4Prefixes`, and `TotalIPv6Prefixes` on the ASN responses are renamed to `TotalIpv4Addresses`, `TotalIpv4Prefixes`, and `TotalIpv6Prefixes`.
- Removed from geolocation `Location`: `CountryCode`, `CountryName`, `IsEuropeanUnion`, and `PrincipalSubdivisionCode`. Removed `IsEuropeanUnion` from both reverse-geocode responses.
- Removed `HazardReport.SecurityThreat` and `UserRisk`, `EmailVerificationResponse.IsValidForReceiving`, and `UserAgentResponse.UserAgentRaw`.
- Removed `Network.ASN`, `Network.Carriers`, and `NetworkByIPResponse.Carriers` (carrier data now lives on the embedded network). Removed `PrefixesListResponse.ASN`, `BGPPrefix.AllocationDate`, `BGPPrefix.TotalAddresses`, `TorExitNode.ASN`, and `TorExitNode.Organisation`.
- Removed `Currency.IsoName` and `CountryInfo.CountryFlagEmojiCode`.
- `NetworkByCIDRResponse.Network` changed from `*Network` to `CidrNetwork`.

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

- `GetAllCountries`. There is no alias.
- `Client.IPGeolocation` and `IPGeolocationAPI`. Use `IpGeolocation` and `IpGeolocationAPI`.
- Typed fields that are not in the public API: `isKnownAsDatacenter`, `isKnownAsBot`, and `isBlacklistedAaTools`. If a response ever contains them, `Extra()` still returns them.
- The README claim that this module offers a GraphQL client. It does not.
- The helper type `LatLng`, which was not part of a response.

### Fixed

- Response models now include the documented fields that 0.1.x dropped, including `hazardReport.isAnycast` as a nullable boolean.
- A missing boolean is no longer decoded as false, a missing number is no longer decoded as 0, and a JSON null string is no longer decoded as "".
- IPv6 `totalAddresses`, `totalAnnounced`, and `size` values above 64 bits decode exactly instead of failing.

### Security

- The API key is no longer sent as a query parameter. Where a response or error would have included the key, it is replaced with `[redacted]`. Nothing of the key is kept.
- Formatting a client, including a copied value with `%+v` or `%#v`, does not print the API key.
- Network error text no longer includes the request query string.

## [0.1.1] - 2026-07-30

### Changed

- The client sends a versioned User-Agent.
- API errors include the server description.

## [0.1.0] - 2026-04-11

### Added

- Initial typed client for IP geolocation, reverse geocoding, verification, and network engineering.
- `SplitIntoPolygons` and `IsMultiPolygon`.
- `NewClientFromEnvironment`.
- `APIError` with status code and body.
