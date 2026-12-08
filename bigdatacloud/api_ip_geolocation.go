package bigdatacloud

import "context"

// IpGeolocationAPI is the IP geolocation group.
type IpGeolocationAPI struct{ c *Client }

// Get returns geolocation for ip. An empty ip is omitted and the server uses
// the caller address. Nil opts omits localityLanguage.
func (a *IpGeolocationAPI) Get(ctx context.Context, ip string, opts *LanguageOptions) (*IpGeolocationResponse, error) {
	q := query{}
	q.str("ip", ip)
	q.language(opts)
	var out IpGeolocationResponse
	if err := a.c.get(ctx, "ip-geolocation", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetFull returns geolocation, the confidence area, and the hazard report.
func (a *IpGeolocationAPI) GetFull(ctx context.Context, ip string, opts *LanguageOptions) (*IpGeolocationFullResponse, error) {
	q := query{}
	q.str("ip", ip)
	q.language(opts)
	var out IpGeolocationFullResponse
	if err := a.c.get(ctx, "ip-geolocation-full", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetWithConfidenceArea returns geolocation and the confidence area.
func (a *IpGeolocationAPI) GetWithConfidenceArea(ctx context.Context, ip string, opts *LanguageOptions) (*IpGeolocationWithConfidenceResponse, error) {
	q := query{}
	q.str("ip", ip)
	q.language(opts)
	var out IpGeolocationWithConfidenceResponse
	if err := a.c.get(ctx, "ip-geolocation-with-confidence", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCountryByIp returns the country for an IP address.
func (a *IpGeolocationAPI) GetCountryByIp(ctx context.Context, ip string, opts *LanguageOptions) (*CountryByIPResponse, error) {
	q := query{}
	q.str("ip", ip)
	q.language(opts)
	var out CountryByIPResponse
	if err := a.c.get(ctx, "country-by-ip", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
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
	if err := a.c.get(ctx, "country-info", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetHazardReport returns the hazard report for an IP address.
func (a *IpGeolocationAPI) GetHazardReport(ctx context.Context, ip string) (*HazardReport, error) {
	q := query{}
	q.str("ip", ip)
	var out HazardReport
	if err := a.c.get(ctx, "hazard-report", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetUserRisk returns a short risk assessment for an IP address.
func (a *IpGeolocationAPI) GetUserRisk(ctx context.Context, ip string) (*UserRisk, error) {
	q := query{}
	q.str("ip", ip)
	var out UserRisk
	if err := a.c.get(ctx, "user-risk", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetNetworkByIp returns the network announcement for an IP address.
func (a *IpGeolocationAPI) GetNetworkByIp(ctx context.Context, ip string, opts *LanguageOptions) (*NetworkByIPResponse, error) {
	q := query{}
	q.str("ip", ip)
	q.language(opts)
	var out NetworkByIPResponse
	if err := a.c.get(ctx, "network-by-ip", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetTimezoneByIp returns the timezone for an IP address.
func (a *IpGeolocationAPI) GetTimezoneByIp(ctx context.Context, ip string, opts *UtcOptions) (*TimeZone, error) {
	q := query{}
	q.str("ip", ip)
	if opts != nil {
		q.i64("utcReference", opts.UtcReference)
	}
	var out TimeZone
	if err := a.c.get(ctx, "timezone-by-ip", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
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
	if err := a.c.get(ctx, "timezone-info", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ParseUserAgent parses a raw user-agent string.
func (a *IpGeolocationAPI) ParseUserAgent(ctx context.Context, userAgentRaw string) (*UserAgentResponse, error) {
	if err := requireText("userAgentRaw", userAgentRaw); err != nil {
		return nil, err
	}
	q := query{"userAgentRaw": userAgentRaw}
	var out UserAgentResponse
	if err := a.c.get(ctx, "user-agent-info", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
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
	if err := a.c.get(ctx, "asn-info", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
