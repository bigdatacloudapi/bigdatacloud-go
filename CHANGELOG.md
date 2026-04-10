# Changelog

All notable changes to the `bigdatacloud-go` SDK will be documented here.

This project follows [Semantic Versioning](https://semver.org/).

---

## [0.1.0] - 2026-04-11

### Initial Release
- Full typed client with 4 API groups: IP Geolocation, Reverse Geocoding, Verification, Network Engineering
- All 13 IP Geolocation endpoints covered
- All 3 Reverse Geocoding endpoints covered
- All 3 Verification endpoints covered (phone + email)
- All 7 Network Engineering endpoints covered
- `SplitIntoPolygons()` and `IsMultiPolygon()` helpers for confidence area polygons
- `NewClientFromEnvironment()` factory reading `BIGDATACLOUD_API_KEY`
- `ValidatePhone` and `ValidatePhoneByIP` require explicit country/IP — never silently uses server IP
- Zero external dependencies — stdlib `net/http` only
- Thread-safe — single shared HTTP connection pool
- Typed `APIError` with `StatusCode` and `Body`
- 4 sample programs verified against live API
