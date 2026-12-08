# BigDataCloud Go SDK

Official Go client for the BigDataCloud REST API: IP geolocation, network engineering, phone and email verification, and reverse geocoding.

[![Go Reference](https://pkg.go.dev/badge/github.com/bigdatacloudapi/bigdatacloud-go.svg)](https://pkg.go.dev/github.com/bigdatacloudapi/bigdatacloud-go)
[![CI](https://github.com/bigdatacloudapi/bigdatacloud-go/actions/workflows/ci.yml/badge.svg)](https://github.com/bigdatacloudapi/bigdatacloud-go/actions/workflows/ci.yml)
[![Licence: MIT](https://img.shields.io/badge/licence-MIT-yellow.svg)](LICENSE)

Zero external dependencies. The client uses the standard library `net/http` only. Go 1.26 or newer.

## Get an API key

Create a key at [bigdatacloud.com/signup](https://www.bigdatacloud.com/signup) (or sign in at [bigdatacloud.com/login](https://www.bigdatacloud.com/login)). Both links are on the [SDK page](https://www.bigdatacloud.com/sdk).

## Install

```bash
go get github.com/bigdatacloudapi/bigdatacloud-go
```

## Quick start

```go
package main

import (
    "context"
    "fmt"
    "log"

    bdc "github.com/bigdatacloudapi/bigdatacloud-go/bigdatacloud"
)

func main() {
    client, err := bdc.NewClientFromEnvironment()
    if err != nil { log.Fatal(err) }
    geo, err := client.IpGeolocation.Get(context.Background(), "54.91.86.70", nil)
    if err != nil { log.Fatal(err) }
    name, city := "", ""
    if geo.Country.Name != nil { name = *geo.Country.Name }
    if geo.Location.City != nil { city = *geo.Location.City }
    fmt.Println(name, city)
}
```

The key is read from the environment variable `BIGDATACLOUD_API_KEY`.

`54.91.86.70` is the documented example address (pending final approval). Sample programs use `bigdatacloud.ExampleIP`, which holds the same value.

## Authentication

`NewClientFromEnvironment` reads `BIGDATACLOUD_API_KEY`. `NewClient` takes the key directly. Every request sends it in the `x-bdc-key` header. It is never placed in the query string, a log line, or an error.

The keyed API is for server-side code. Do not put a key in a browser, a mobile app, or any other client that ships to end users. Keyless client-side packages for browsers and apps are listed on the [SDK page](https://www.bigdatacloud.com/sdk).

Optional settings: `WithBaseURL` (default `https://api-bdc.net`), `WithTimeout` (default 30 seconds), `WithMaxRetries` (default 2), and `WithHTTPClient`.

## All endpoints

Go group fields are `IpGeolocation`, `NetworkEngineering`, `Verification`, and `ReverseGeocoding`. Optional parameters are omitted unless you set them. Pass `nil` when you want the server defaults.

| Group | Method | Endpoint | Docs |
|---|---|---|---|
| ipGeolocation | `GetAsnInfo` | `/data/asn-info` | [docs](https://www.bigdatacloud.com/docs/ip-geolocation/asn-short-info-api) |
| ipGeolocation | `GetCountryByIp` | `/data/country-by-ip` | [docs](https://www.bigdatacloud.com/docs/ip-geolocation/country-by-ip-address-api) |
| ipGeolocation | `GetCountryInfo` | `/data/country-info` | [docs](https://www.bigdatacloud.com/docs/ip-geolocation/country-info-api) |
| ipGeolocation | `GetHazardReport` | `/data/hazard-report` | [docs](https://www.bigdatacloud.com/docs/ip-geolocation/hazard-report-api) |
| ipGeolocation | `Get` | `/data/ip-geolocation` | [docs](https://www.bigdatacloud.com/docs/ip-geolocation/ip-address-geolocation-api) |
| ipGeolocation | `GetFull` | `/data/ip-geolocation-full` | [docs](https://www.bigdatacloud.com/docs/ip-geolocation/ip-address-geolocation-with-confidence-area-and-hazard-report-api) |
| ipGeolocation | `GetWithConfidenceArea` | `/data/ip-geolocation-with-confidence` | [docs](https://www.bigdatacloud.com/docs/ip-geolocation/ip-address-geolocation-with-confidence-area-api) |
| ipGeolocation | `GetNetworkByIp` | `/data/network-by-ip` | [docs](https://www.bigdatacloud.com/docs/ip-geolocation/network-by-ip-address-api) |
| ipGeolocation | `GetTimezoneByIp` | `/data/timezone-by-ip` | [docs](https://www.bigdatacloud.com/docs/ip-geolocation/timezone-by-ip-address-api) |
| ipGeolocation | `GetTimezoneByIanaId` | `/data/timezone-info` | [docs](https://www.bigdatacloud.com/docs/ip-geolocation/timezone-info-api) |
| ipGeolocation | `ParseUserAgent` | `/data/user-agent-info` | [docs](https://www.bigdatacloud.com/docs/ip-geolocation/user-agent-parser-api) |
| ipGeolocation | `GetUserRisk` | `/data/user-risk` | [docs](https://www.bigdatacloud.com/docs/ip-geolocation/user-risk-api) |
| networkEngineering | `GetAsnInfoFull` | `/data/asn-info-full` | [docs](https://www.bigdatacloud.com/docs/network-engineering/asn-info-extended-api) |
| networkEngineering | `GetReceivingFrom` | `/data/asn-info-receiving-from` | [docs](https://www.bigdatacloud.com/docs/network-engineering/asn-info-receiving-from) |
| networkEngineering | `GetTransitTo` | `/data/asn-info-transit-to` | [docs](https://www.bigdatacloud.com/docs/network-engineering/asn-info-transit-to) |
| networkEngineering | `GetAsnRankList` | `/data/asn-rank-list` | [docs](https://www.bigdatacloud.com/docs/network-engineering/asn-rank-list) |
| networkEngineering | `GetBgpPrefixes` | `/data/prefixes-list` | [docs](https://www.bigdatacloud.com/docs/network-engineering/bgp-active-prefixes-api) |
| networkEngineering | `GetAddressSpaceStatsIpv4` | `/data/address-space-stats-ipv4` | [docs](https://www.bigdatacloud.com/docs/network-engineering/ipv4-address-space-monitoring-api) |
| networkEngineering | `GetNetworksByCidr` | `/data/network-by-cidr` | [docs](https://www.bigdatacloud.com/docs/network-engineering/networks-by-cidr-api) |
| networkEngineering | `GetTorExitNodes` | `/data/tor-exit-nodes-list` | [docs](https://www.bigdatacloud.com/docs/network-engineering/tor-exit-nodes-geolocated-api) |
| verification | `VerifyEmail` | `/data/email-verify` | [docs](https://www.bigdatacloud.com/docs/phone-email-verification/email-verify-api) |
| verification | `ValidatePhone` | `/data/phone-number-validate` | [docs](https://www.bigdatacloud.com/docs/phone-email-verification/phone-number-validation-api) |
| verification | `ValidatePhoneByIp` | `/data/phone-number-validate-by-ip` | [docs](https://www.bigdatacloud.com/docs/phone-email-verification/phone-number-validation-by-ip-address-api) |
| reverseGeocoding | `ReverseGeocode` | `/data/reverse-geocode` | [docs](https://www.bigdatacloud.com/docs/reverse-geocoding/reverse-geocode-to-city-api) |
| reverseGeocoding | `ReverseGeocodeWithTimezone` | `/data/reverse-geocode-with-timezone` | [docs](https://www.bigdatacloud.com/docs/reverse-geocoding/reverse-geocode-with-timezone) |
| reverseGeocoding | `GetTimezoneByLocation` | `/data/timezone-by-location` | [docs](https://www.bigdatacloud.com/docs/reverse-geocoding/timezone-by-location-api) |

`GetReceivingFrom` and `GetTransitTo` always send `batchSize` and `offset`. Nil options use 10 and 0. `batchSize` above the documented maximum is rejected before the request.

There is also `Client.Request(ctx, path, params)`, which returns the raw JSON for any path under `/data/`.

## Common recipes

Confidence areas can contain more than one polygon in a single slice. Split them before drawing:

```go
geo, err := client.IpGeolocation.GetWithConfidenceArea(ctx, "54.91.86.70", nil)
if err != nil { log.Fatal(err) }
for i, ring := range bdc.SplitIntoPolygons(geo.ConfidenceArea) {
    fmt.Printf("ring %d has %d points\n", i+1, len(ring))
}
```

Page through a list. Leave the next offset at `Total` when you have read every row:

```go
var offset int64
batch := int64(10)
page, err := client.NetworkEngineering.GetAsnRankList(ctx, &bdc.RankListOptions{
    BatchSize: &batch, Offset: &offset, Sort: "rank", Order: "asc",
})
if err != nil { log.Fatal(err) }
fmt.Println(page.Total, len(page.ASNs))
```

Hazard report. Booleans are pointers: nil means the field was absent, not false.

```go
report, err := client.IpGeolocation.GetHazardReport(ctx, "54.91.86.70")
if err != nil { log.Fatal(err) }
if report.IsAnycast != nil {
    fmt.Println("anycast", *report.IsAnycast)
}
fmt.Println("hosting likelihood", report.HostingLikelihood)
```

Reverse geocoding uses Adelaide coordinates in the docs sample:

```go
place, err := client.ReverseGeocoding.ReverseGeocode(ctx, -34.93129, 138.59669, nil)
if err != nil { log.Fatal(err) }
if place.City != nil && place.CountryName != nil {
    fmt.Println(*place.City, *place.CountryName)
}
```

Runnable copies of all 26 calls are in `samples/`.

## Errors

Failures are `*bdc.APIError`. `errors.Is` matches a sentinel, and `errors.As` exposes the HTTP status, the server description, the path, and the body. The API key is never included.

| Kind | Sentinel | When |
|---|---|---|
| `Configuration` | `ErrConfiguration` | Missing key, or a value rejected before the request |
| `InvalidKey` | `ErrInvalidKey` | 403 whose description is "access denied or your quota limit has been exceeded" |
| `QuotaExceeded` | `ErrQuotaExceeded` | 403 whose description contains both "monthly" and "reached" |
| `AccessDenied` | `ErrAccessDenied` | Any other 403 |
| `NotFound` | `ErrNotFound` | 404 |
| `InvalidRequest` | `ErrInvalidRequest` | 400, 401, 405, 406, and other 4xx |
| `Server` | `ErrServer` | 5xx after retries, or a response that is not valid JSON |
| `Network` | `ErrNetwork` | Connection failure or timeout. The query string is omitted |

Only idempotent GETs are retried, and only on a network error or HTTP 500, 502, 503, or 504. The wait is exponential with jitter, at most `maxRetries` extra attempts.

```go
geo, err := client.IpGeolocation.Get(ctx, "54.91.86.70", nil)
if errors.Is(err, bdc.ErrQuotaExceeded) { log.Fatal("monthly quota exceeded") }
var apiErr *bdc.APIError
if errors.As(err, &apiErr) { log.Printf("%s %d %s", apiErr.Kind, apiErr.StatusCode, apiErr.Description) }
```

## Raw and extra fields

Every response object keeps the original JSON on `Raw` and any key the typed model does not know on `Extra` (nested objects included). A field added by the API is readable the day it ships. Missing booleans, numbers, and strings stay nil. A JSON null never becomes false, 0, or an empty string. `totalAddresses`, `totalAnnounced`, and `size` are `*BigCount` values, so an IPv6 count larger than 64 bits is kept exactly.

```go
fmt.Println(string(geo.Extra["someFutureField"]))
fmt.Println(string(geo.Raw))
```

## Versioning and changelog

This module follows [semantic versioning](https://semver.org/). The version constant is `bigdatacloud.Version` (`0.2.0`). The module path stays `github.com/bigdatacloudapi/bigdatacloud-go`; a `v2` path is not used. Publish by tagging `v0.2.0`. See [CHANGELOG.md](CHANGELOG.md).

0.2.0 removes `GetAllCountries` and changes several signatures. Renamed methods remain as deprecated aliases with their previous signatures. See the changelog for the list.

## Support and licence

Questions: [support@bigdatacloud.com](mailto:support@bigdatacloud.com).

API documentation: [bigdatacloud.com/docs](https://www.bigdatacloud.com/docs).

[MIT licence](LICENSE).

## Contributing

```bash
go build ./... && go vet ./...
go test ./...
python3 scripts/sdk_coverage_check.py --manifest endpoints.json --src bigdatacloud --docs README.md --docs samples --docs testdata
```

`go build ./... && go vet ./...` is the local release dry run. The release workflow builds and vets on a `v*` tag and then waits on the GitHub environment `release`. The module proxy serves the tag itself; nothing is uploaded to a registry from this repository.
