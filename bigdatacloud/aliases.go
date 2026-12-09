package bigdatacloud

import "context"

// Deprecated names keep the previous signatures and call the canonical methods.
// Empty optional strings are omitted. Required paging values are sent as given.

// GetCountryByIP calls GetCountryByIp.
//
// Deprecated: use GetCountryByIp.
func (a *IpGeolocationAPI) GetCountryByIP(ctx context.Context, ip, localityLanguage string) (*CountryByIPResponse, error) {
	return a.GetCountryByIp(ctx, ip, &LanguageOptions{LocalityLanguage: localityLanguage})
}

// GetNetworkByIP calls GetNetworkByIp.
//
// Deprecated: use GetNetworkByIp.
func (a *IpGeolocationAPI) GetNetworkByIP(ctx context.Context, ip, localityLanguage string) (*NetworkByIPResponse, error) {
	return a.GetNetworkByIp(ctx, ip, &LanguageOptions{LocalityLanguage: localityLanguage})
}

// GetTimezoneByIP calls GetTimezoneByIp.
//
// Deprecated: use GetTimezoneByIp.
func (a *IpGeolocationAPI) GetTimezoneByIP(ctx context.Context, ip string) (*TimeZone, error) {
	return a.GetTimezoneByIp(ctx, ip, nil)
}

// GetTimezoneByIANAID calls GetTimezoneByIanaId.
//
// Deprecated: use GetTimezoneByIanaId.
func (a *IpGeolocationAPI) GetTimezoneByIANAID(ctx context.Context, ianaTimeZoneID string) (*TimeZone, error) {
	return a.GetTimezoneByIanaId(ctx, ianaTimeZoneID, nil)
}

// GetASNInfo calls GetAsnInfo.
//
// Deprecated: use GetAsnInfo.
func (a *IpGeolocationAPI) GetASNInfo(ctx context.Context, asn, localityLanguage string) (*AsnInfoResponse, error) {
	return a.GetAsnInfo(ctx, asn, &LanguageOptions{LocalityLanguage: localityLanguage})
}

// GetASNInfoFull calls GetAsnInfoFull.
//
// Deprecated: use GetAsnInfoFull.
func (a *NetworkEngineeringAPI) GetASNInfoFull(ctx context.Context, asn, localityLanguage string) (*AsnInfoFullResponse, error) {
	return a.GetAsnInfoFull(ctx, asn, &AsnFullOptions{LocalityLanguage: localityLanguage})
}

// GetBGPPrefixes calls GetBgpPrefixes.
// ipv4, batchSize, and offset are always sent.
//
// Deprecated: use GetBgpPrefixes.
func (a *NetworkEngineeringAPI) GetBGPPrefixes(ctx context.Context, asn string, ipv4 bool, batchSize, offset int) (*PrefixesListResponse, error) {
	b := int64(batchSize)
	o := int64(offset)
	return a.GetBgpPrefixes(ctx, &BgpPrefixOptions{
		Asn:       asn,
		IsV4:      &ipv4,
		BatchSize: &b,
		Offset:    &o,
	})
}

// GetNetworksByCIDR calls GetNetworksByCidr.
//
// Deprecated: use GetNetworksByCidr.
func (a *NetworkEngineeringAPI) GetNetworksByCIDR(ctx context.Context, cidr, localityLanguage string) (*NetworkByCIDRResponse, error) {
	return a.GetNetworksByCidr(ctx, cidr, &CidrOptions{LocalityLanguage: localityLanguage})
}

// GetASNRankList calls GetAsnRankList.
// batchSize and offset are always sent.
//
// Deprecated: use GetAsnRankList.
func (a *NetworkEngineeringAPI) GetASNRankList(ctx context.Context, batchSize, offset int) (*AsnRankListResponse, error) {
	b := int64(batchSize)
	o := int64(offset)
	return a.GetAsnRankList(ctx, &RankListOptions{BatchSize: &b, Offset: &o})
}

// ValidatePhoneByIP calls ValidatePhoneByIp.
// An empty ip is rejected here, matching the previous method.
//
// Deprecated: use ValidatePhoneByIp. The canonical method allows an empty ip.
func (a *VerificationAPI) ValidatePhoneByIP(ctx context.Context, phoneNumber, ip string) (*PhoneValidationResponse, error) {
	if err := requireText("ip", ip); err != nil {
		return nil, err
	}
	return a.ValidatePhoneByIp(ctx, phoneNumber, &PhoneByIPOptions{IP: ip})
}
