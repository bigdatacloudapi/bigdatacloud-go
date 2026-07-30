// Package bigdatacloud provides the official Go client for BigDataCloud APIs.
//
// Create a client once and reuse it — it is safe for concurrent use.
//
//	client, err := bigdatacloud.NewClientFromEnvironment()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer client.Close()
//
//	geo, err := client.IPGeolocation.Get(ctx, "1.1.1.1", "en")
package bigdatacloud

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api-bdc.net/data/"
	defaultTimeout = 30 * time.Second

	// Version is the SDK version. Bump alongside the git tag when releasing.
	Version = "0.1.1"
)

// userAgent identifies official SDK traffic to BigDataCloud,
// e.g. "bigdatacloud-go/0.1.1 (go1.21.0)".
var userAgent = fmt.Sprintf("bigdatacloud-go/%s (%s)", Version, runtime.Version())

// APIError is returned when BigDataCloud responds with a non-2xx status.
type APIError struct {
	StatusCode int
	Endpoint   string
	Body       string

	// Description is the API's own "description" field, when present.
	// BigDataCloud REST errors are shaped {"status":403,"description":"..."} —
	// e.g. "access denied or your quota limit has been exceeded".
	Description string
}

func (e *APIError) Error() string {
	if e.Description != "" {
		return fmt.Sprintf("bigdatacloud: API error %d on '%s': %s",
			e.StatusCode, e.Endpoint, e.Description)
	}
	return fmt.Sprintf("bigdatacloud: API error %d on '%s'", e.StatusCode, e.Endpoint)
}

// describeError extracts the API's "description" field from an error payload.
// Returns an empty string when the body is absent or not the expected shape.
func describeError(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	var payload struct {
		Description string `json:"description"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return "" // Non-JSON error body — caller falls back to the generic message.
	}
	return payload.Description
}

// Client is the BigDataCloud API client.
// Create with NewClient or NewClientFromEnvironment.
// Safe for concurrent use by multiple goroutines.
type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client

	// IPGeolocation provides the IP Geolocation package endpoints.
	IPGeolocation *IPGeolocationAPI
	// ReverseGeocoding provides the Reverse Geocoding package endpoints.
	ReverseGeocoding *ReverseGeocodingAPI
	// Verification provides the Phone & Email Verification package endpoints.
	Verification *VerificationAPI
	// NetworkEngineering provides the Network Engineering package endpoints.
	NetworkEngineering *NetworkEngineeringAPI
}

// NewClient creates a Client with the given API key and default settings.
func NewClient(apiKey string) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("bigdatacloud: API key must not be empty")
	}
	c := &Client{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		http:    &http.Client{Timeout: defaultTimeout},
	}
	c.IPGeolocation = &IPGeolocationAPI{c: c}
	c.ReverseGeocoding = &ReverseGeocodingAPI{c: c}
	c.Verification = &VerificationAPI{c: c}
	c.NetworkEngineering = &NetworkEngineeringAPI{c: c}
	return c, nil
}

// NewClientFromEnvironment creates a Client reading the API key from
// the BIGDATACLOUD_API_KEY environment variable.
func NewClientFromEnvironment() (*Client, error) {
	key := os.Getenv("BIGDATACLOUD_API_KEY")
	if key == "" {
		return nil, fmt.Errorf(
			"bigdatacloud: BIGDATACLOUD_API_KEY environment variable is not set",
		)
	}
	return NewClient(key)
}

// Close is a no-op provided for API symmetry; the underlying http.Client
// manages its own connection pool and does not require explicit closing.
func (c *Client) Close() {}

// get executes a GET request against endpoint with the given params,
// appends the API key, and deserialises the response into dest.
func (c *Client) get(ctx context.Context, endpoint string, params map[string]string, dest interface{}) error {
	u, err := url.Parse(c.baseURL + endpoint)
	if err != nil {
		return err
	}
	q := u.Query()
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	q.Set("key", c.apiKey)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	// Go's transport adds Accept-Encoding: gzip and decompresses transparently
	// when the header is not set explicitly, so we deliberately leave it alone.

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{
			StatusCode:  resp.StatusCode,
			Endpoint:    endpoint,
			Body:        string(body),
			Description: describeError(body),
		}
	}

	if err := json.Unmarshal(body, dest); err != nil {
		return fmt.Errorf(
			"bigdatacloud: could not decode the response from '%s': %w", endpoint, err)
	}
	return nil
}

// ── IP Geolocation ────────────────────────────────────────────────────────────

// IPGeolocationAPI provides the IP Geolocation package endpoints.
type IPGeolocationAPI struct{ c *Client }

// Get returns geolocation data for the given IP address.
// Pass an empty ip to use the caller's IP.
func (a *IPGeolocationAPI) Get(ctx context.Context, ip, localityLanguage string) (*IpGeolocationResponse, error) {
	p := map[string]string{"localityLanguage": lang(localityLanguage)}
	if ip != "" { p["ip"] = ip }
	var r IpGeolocationResponse
	return &r, a.c.get(ctx, "ip-geolocation", p, &r)
}

// GetWithConfidenceArea returns geolocation including the confidence area polygon(s).
func (a *IPGeolocationAPI) GetWithConfidenceArea(ctx context.Context, ip, localityLanguage string) (*IpGeolocationWithConfidenceAreaResponse, error) {
	p := map[string]string{"localityLanguage": lang(localityLanguage)}
	if ip != "" { p["ip"] = ip }
	var r IpGeolocationWithConfidenceAreaResponse
	return &r, a.c.get(ctx, "ip-geolocation-with-confidence", p, &r)
}

// GetFull returns full geolocation including confidence area and hazard report.
func (a *IPGeolocationAPI) GetFull(ctx context.Context, ip, localityLanguage string) (*IpGeolocationFullResponse, error) {
	p := map[string]string{"localityLanguage": lang(localityLanguage)}
	if ip != "" { p["ip"] = ip }
	var r IpGeolocationFullResponse
	return &r, a.c.get(ctx, "ip-geolocation-full", p, &r)
}

// GetCountryByIP returns country information for the given IP address.
func (a *IPGeolocationAPI) GetCountryByIP(ctx context.Context, ip, localityLanguage string) (*CountryByIPResponse, error) {
	p := map[string]string{"localityLanguage": lang(localityLanguage)}
	if ip != "" { p["ip"] = ip }
	var r CountryByIPResponse
	return &r, a.c.get(ctx, "country-by-ip", p, &r)
}

// GetCountryInfo returns detailed information about a country by ISO code.
func (a *IPGeolocationAPI) GetCountryInfo(ctx context.Context, countryCode, localityLanguage string) (*CountryInfo, error) {
	p := map[string]string{"code": countryCode, "localityLanguage": lang(localityLanguage)}
	var r CountryInfo
	return &r, a.c.get(ctx, "country-info", p, &r)
}

// GetAllCountries returns a list of all countries with full details.
func (a *IPGeolocationAPI) GetAllCountries(ctx context.Context, localityLanguage string) ([]CountryInfo, error) {
	p := map[string]string{"localityLanguage": lang(localityLanguage)}
	var r []CountryInfo
	return r, a.c.get(ctx, "countries", p, &r)
}

// GetHazardReport returns a detailed hazard and threat report for an IP.
func (a *IPGeolocationAPI) GetHazardReport(ctx context.Context, ip string) (*HazardReport, error) {
	p := map[string]string{}
	if ip != "" { p["ip"] = ip }
	var r HazardReport
	return &r, a.c.get(ctx, "hazard-report", p, &r)
}

// GetUserRisk returns a risk assessment suitable for e-commerce and sign-up flows.
func (a *IPGeolocationAPI) GetUserRisk(ctx context.Context, ip string) (*UserRisk, error) {
	p := map[string]string{}
	if ip != "" { p["ip"] = ip }
	var r UserRisk
	return &r, a.c.get(ctx, "user-risk", p, &r)
}

// GetASNInfo returns short ASN information (no peers/transit lists).
func (a *IPGeolocationAPI) GetASNInfo(ctx context.Context, asn, localityLanguage string) (*AsnInfoResponse, error) {
	p := map[string]string{"asn": asn, "localityLanguage": lang(localityLanguage)}
	var r AsnInfoResponse
	return &r, a.c.get(ctx, "asn-info", p, &r)
}

// GetNetworkByIP returns detailed network information for an IP address.
func (a *IPGeolocationAPI) GetNetworkByIP(ctx context.Context, ip, localityLanguage string) (*NetworkByIPResponse, error) {
	p := map[string]string{"ip": ip, "localityLanguage": lang(localityLanguage)}
	var r NetworkByIPResponse
	return &r, a.c.get(ctx, "network-by-ip", p, &r)
}

// GetTimezoneByIANAID returns timezone information for an IANA timezone ID.
func (a *IPGeolocationAPI) GetTimezoneByIANAID(ctx context.Context, ianaTimeZoneID string) (*TimezoneResponse, error) {
	p := map[string]string{"timeZoneId": ianaTimeZoneID}
	var r TimezoneResponse
	return &r, a.c.get(ctx, "timezone-info", p, &r)
}

// GetTimezoneByIP returns timezone information for an IP address.
func (a *IPGeolocationAPI) GetTimezoneByIP(ctx context.Context, ip string) (*TimezoneResponse, error) {
	p := map[string]string{}
	if ip != "" { p["ip"] = ip }
	var r TimezoneResponse
	return &r, a.c.get(ctx, "timezone-by-ip", p, &r)
}

// ParseUserAgent parses a User-Agent string into device, OS, and browser info.
func (a *IPGeolocationAPI) ParseUserAgent(ctx context.Context, userAgentString string) (*UserAgentResponse, error) {
	if userAgentString == "" {
		return nil, fmt.Errorf("bigdatacloud: userAgentString must not be empty")
	}
	p := map[string]string{"userAgentRaw": userAgentString}
	var r UserAgentResponse
	return &r, a.c.get(ctx, "user-agent-info", p, &r)
}

// ── Reverse Geocoding ─────────────────────────────────────────────────────────

// ReverseGeocodingAPI provides the Reverse Geocoding package endpoints.
type ReverseGeocodingAPI struct{ c *Client }

// ReverseGeocode converts GPS coordinates to city, locality, subdivision, and country.
func (a *ReverseGeocodingAPI) ReverseGeocode(ctx context.Context, latitude, longitude float64, localityLanguage string) (*ReverseGeocodeResponse, error) {
	p := map[string]string{
		"latitude":         strconv.FormatFloat(latitude, 'f', -1, 64),
		"longitude":        strconv.FormatFloat(longitude, 'f', -1, 64),
		"localityLanguage": lang(localityLanguage),
	}
	var r ReverseGeocodeResponse
	return &r, a.c.get(ctx, "reverse-geocode", p, &r)
}

// ReverseGeocodeWithTimezone converts GPS coordinates to locality and timezone.
func (a *ReverseGeocodingAPI) ReverseGeocodeWithTimezone(ctx context.Context, latitude, longitude float64, localityLanguage string) (*ReverseGeocodeWithTimezoneResponse, error) {
	p := map[string]string{
		"latitude":         strconv.FormatFloat(latitude, 'f', -1, 64),
		"longitude":        strconv.FormatFloat(longitude, 'f', -1, 64),
		"localityLanguage": lang(localityLanguage),
	}
	var r ReverseGeocodeWithTimezoneResponse
	return &r, a.c.get(ctx, "reverse-geocode-with-timezone", p, &r)
}

// GetTimezoneByLocation returns timezone information for GPS coordinates.
func (a *ReverseGeocodingAPI) GetTimezoneByLocation(ctx context.Context, latitude, longitude float64) (*TimezoneResponse, error) {
	p := map[string]string{
		"latitude":  strconv.FormatFloat(latitude, 'f', -1, 64),
		"longitude": strconv.FormatFloat(longitude, 'f', -1, 64),
	}
	var r TimezoneResponse
	return &r, a.c.get(ctx, "timezone-by-location", p, &r)
}

// ── Verification ─────────────────────────────────────────────────────────────

// VerificationAPI provides the Phone & Email Verification package endpoints.
type VerificationAPI struct{ c *Client }

// ValidatePhone validates a phone number. countryCode (e.g. "AU") is required.
// If you know the caller's IP but not their country, use ValidatePhoneByIP instead.
func (a *VerificationAPI) ValidatePhone(ctx context.Context, phoneNumber, countryCode string) (*PhoneValidationResponse, error) {
	if phoneNumber == "" {
		return nil, fmt.Errorf("bigdatacloud: phoneNumber must not be empty")
	}
	if countryCode == "" {
		return nil, fmt.Errorf(
			"bigdatacloud: countryCode is required for ValidatePhone (e.g. \"AU\"). " +
				"If you know the caller's IP, use ValidatePhoneByIP instead",
		)
	}
	p := map[string]string{"number": phoneNumber, "countryCode": countryCode}
	var r PhoneValidationResponse
	return &r, a.c.get(ctx, "phone-number-validate", p, &r)
}

// ValidatePhoneByIP validates a phone number using ip for country detection.
// ip must be the end user's IP address — never the server's.
func (a *VerificationAPI) ValidatePhoneByIP(ctx context.Context, phoneNumber, ip string) (*PhoneValidationByIPResponse, error) {
	if phoneNumber == "" {
		return nil, fmt.Errorf("bigdatacloud: phoneNumber must not be empty")
	}
	if ip == "" {
		return nil, fmt.Errorf(
			"bigdatacloud: ip is required for ValidatePhoneByIP — pass the end user's IP. " +
				"If you know the country, use ValidatePhone with countryCode instead",
		)
	}
	p := map[string]string{"number": phoneNumber, "ip": ip}
	var r PhoneValidationByIPResponse
	return &r, a.c.get(ctx, "phone-number-validate-by-ip", p, &r)
}

// VerifyEmail verifies an email address — checks syntax, mail server, and disposable status.
func (a *VerificationAPI) VerifyEmail(ctx context.Context, emailAddress string) (*EmailVerificationResponse, error) {
	if emailAddress == "" {
		return nil, fmt.Errorf("bigdatacloud: emailAddress must not be empty")
	}
	p := map[string]string{"emailAddress": emailAddress}
	var r EmailVerificationResponse
	return &r, a.c.get(ctx, "email-verify", p, &r)
}

// ── Network Engineering ───────────────────────────────────────────────────────

// NetworkEngineeringAPI provides the Network Engineering package endpoints.
type NetworkEngineeringAPI struct{ c *Client }

// GetASNInfoFull returns extended ASN info including peers, transit, and service area.
func (a *NetworkEngineeringAPI) GetASNInfoFull(ctx context.Context, asn, localityLanguage string) (*AsnInfoFullResponse, error) {
	p := map[string]string{"asn": asn, "localityLanguage": lang(localityLanguage)}
	var r AsnInfoFullResponse
	return &r, a.c.get(ctx, "asn-info-full", p, &r)
}

// GetReceivingFrom returns upstream providers (ASNs this ASN receives traffic from).
func (a *NetworkEngineeringAPI) GetReceivingFrom(ctx context.Context, asn string, batchSize, offset int, localityLanguage string) (*AsnPeersResponse, error) {
	p := map[string]string{
		"asn": asn, "batchSize": strconv.Itoa(batchSize),
		"offset": strconv.Itoa(offset), "localityLanguage": lang(localityLanguage),
	}
	var r AsnPeersResponse
	return &r, a.c.get(ctx, "asn-info-receiving-from", p, &r)
}

// GetTransitTo returns downstream peers (ASNs this ASN provides transit to).
func (a *NetworkEngineeringAPI) GetTransitTo(ctx context.Context, asn string, batchSize, offset int, localityLanguage string) (*AsnTransitResponse, error) {
	p := map[string]string{
		"asn": asn, "batchSize": strconv.Itoa(batchSize),
		"offset": strconv.Itoa(offset), "localityLanguage": lang(localityLanguage),
	}
	var r AsnTransitResponse
	return &r, a.c.get(ctx, "asn-info-transit-to", p, &r)
}

// GetBGPPrefixes returns paginated active BGP prefixes for an ASN.
// Set ipv4 to true for IPv4 prefixes, false for IPv6.
func (a *NetworkEngineeringAPI) GetBGPPrefixes(ctx context.Context, asn string, ipv4 bool, batchSize, offset int) (*PrefixesListResponse, error) {
	isv4 := "false"
	if ipv4 { isv4 = "true" }
	p := map[string]string{
		"asn": asn, "isv4": isv4,
		"batchSize": strconv.Itoa(batchSize), "offset": strconv.Itoa(offset),
	}
	var r PrefixesListResponse
	return &r, a.c.get(ctx, "prefixes-list", p, &r)
}

// GetNetworksByCIDR returns all networks announced on BGP within a CIDR range.
func (a *NetworkEngineeringAPI) GetNetworksByCIDR(ctx context.Context, cidr, localityLanguage string) (*NetworkByCIDRResponse, error) {
	p := map[string]string{"cidr": cidr, "localityLanguage": lang(localityLanguage)}
	var r NetworkByCIDRResponse
	return &r, a.c.get(ctx, "network-by-cidr", p, &r)
}

// GetASNRankList returns a paginated ranked list of ASNs by IPv4 address space.
func (a *NetworkEngineeringAPI) GetASNRankList(ctx context.Context, batchSize, offset int) (*AsnRankListResponse, error) {
	p := map[string]string{"batchSize": strconv.Itoa(batchSize), "offset": strconv.Itoa(offset)}
	var r AsnRankListResponse
	return &r, a.c.get(ctx, "asn-rank-list", p, &r)
}

// GetTorExitNodes returns a paginated list of active Tor exit nodes.
func (a *NetworkEngineeringAPI) GetTorExitNodes(ctx context.Context, batchSize, offset int) (*TorExitNodesResponse, error) {
	p := map[string]string{"batchSize": strconv.Itoa(batchSize), "offset": strconv.Itoa(offset)}
	var r TorExitNodesResponse
	return &r, a.c.get(ctx, "tor-exit-nodes-list", p, &r)
}

// ── helpers ───────────────────────────────────────────────────────────────────

func lang(l string) string {
	if l == "" { return "en" }
	return l
}
