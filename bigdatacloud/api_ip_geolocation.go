package bigdatacloud

import "context"

// IpGeolocationAPI is the IP geolocation group.
type IpGeolocationAPI struct{ c *Client }

// IPGeolocationAPI is a compatibility name for IpGeolocationAPI.
//
// Deprecated: use IpGeolocationAPI.
type IPGeolocationAPI = IpGeolocationAPI

// Get returns geolocation for ip. An empty ip is omitted and the server uses
// the caller address. Nil opts omits localityLanguage.
func (a *IpGeolocationAPI) Get(ctx context.Context, ip string, opts *LanguageOptions) (*IpGeolocationResponse, error) {
	q := query{}
	q.str("ip", ip)
	q.language(opts)
	var out IpGeolocationResponse
	return &out, a.c.get(ctx, "ip-geolocation", q, &out)
}

// GetFull returns geolocation, the confidence area, and the hazard report.
func (a *IpGeolocationAPI) GetFull(ctx context.Context, ip string, opts *LanguageOptions) (*IpGeolocationFullResponse, error) {
	q := query{}
	q.str("ip", ip)
	q.language(opts)
	var out IpGeolocationFullResponse
	return &out, a.c.get(ctx, "ip-geolocation-full", q, &out)
}

// GetWithConfidenceArea returns geolocation and the confidence area.
func (a *IpGeolocationAPI) GetWithConfidenceArea(ctx context.Context, ip string, opts *LanguageOptions) (*IpGeolocationWithConfidenceResponse, error) {
	q := query{}
	q.str("ip", ip)
	q.language(opts)
	var out IpGeolocationWithConfidenceResponse
	return &out, a.c.get(ctx, "ip-geolocation-with-confidence", q, &out)
}

// GetCountryByIp returns the country for an IP address.
func (a *IpGeolocationAPI) GetCountryByIp(ctx context.Context, ip string, opts *LanguageOptions) (*CountryByIPResponse, error) {
	q := query{}
	q.str("ip", ip)
	q.language(opts)
	var out CountryByIPResponse
	return &out, a.c.get(ctx, "country-by-ip", q, &out)
}

// GetCountryInfo returns the country record for an ISO code.
func (a *IpGeolocationAPI) GetCountryInfo(ctx context.Context, code string, opts *LanguageOptions) (*Country, error) {
	if err := requireText("code", code); err != nil {
		return nil, err
	}
	q := query{}
	q.str("code", code)
	q.language(opts)
	var out Country
	return &out, a.c.get(ctx, "country-info", q, &out)
}

// GetHazardReport returns the hazard report for an IP address.
func (a *IpGeolocationAPI) GetHazardReport(ctx context.Context, ip string) (*HazardReport, error) {
	q := query{}
	q.str("ip", ip)
	var out HazardReport
	return &out, a.c.get(ctx, "hazard-report", q, &out)
}

// GetUserRisk returns a short risk assessment for an IP address.
func (a *IpGeolocationAPI) GetUserRisk(ctx context.Context, ip string) (*UserRisk, error) {
	q := query{}
	q.str("ip", ip)
	var out UserRisk
	return &out, a.c.get(ctx, "user-risk", q, &out)
}

// GetNetworkByIp returns the network announcement for an IP address.
func (a *IpGeolocationAPI) GetNetworkByIp(ctx context.Context, ip string, opts *LanguageOptions) (*NetworkByIPResponse, error) {
	q := query{}
	q.str("ip", ip)
	q.language(opts)
	var out NetworkByIPResponse
	return &out, a.c.get(ctx, "network-by-ip", q, &out)
}

// GetTimezoneByIp returns the timezone for an IP address.
func (a *IpGeolocationAPI) GetTimezoneByIp(ctx context.Context, ip string, opts *UtcOptions) (*TimeZone, error) {
	q := query{}
	q.str("ip", ip)
	if opts != nil {
		q.i64("utcReference", opts.UtcReference)
	}
	var out TimeZone
	return &out, a.c.get(ctx, "timezone-by-ip", q, &out)
}

// GetTimezoneByIanaId returns the timezone for an IANA time zone id.
func (a *IpGeolocationAPI) GetTimezoneByIanaId(ctx context.Context, timeZoneID string, opts *UtcOptions) (*TimeZone, error) {
	if err := requireText("timeZoneId", timeZoneID); err != nil {
		return nil, err
	}
	q := query{}
	q.str("timeZoneId", timeZoneID)
	if opts != nil {
		q.i64("utcReference", opts.UtcReference)
	}
	var out TimeZone
	return &out, a.c.get(ctx, "timezone-info", q, &out)
}

// ParseUserAgent parses a raw user-agent string.
func (a *IpGeolocationAPI) ParseUserAgent(ctx context.Context, userAgentRaw string) (*UserAgentResponse, error) {
	if err := requireText("userAgentRaw", userAgentRaw); err != nil {
		return nil, err
	}
	q := query{"userAgentRaw": userAgentRaw}
	var out UserAgentResponse
	return &out, a.c.get(ctx, "user-agent-info", q, &out)
}

// GetAsnInfo returns the short ASN record.
func (a *IpGeolocationAPI) GetAsnInfo(ctx context.Context, asn string, opts *LanguageOptions) (*AsnInfoResponse, error) {
	if err := requireText("asn", asn); err != nil {
		return nil, err
	}
	q := query{}
	q.str("asn", asn)
	q.language(opts)
	var out AsnInfoResponse
	return &out, a.c.get(ctx, "asn-info", q, &out)
}
