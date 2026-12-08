package bigdatacloud

import "encoding/json"

// Booleans, numbers, and strings are pointers so a missing or JSON null value
// stays nil. A missing boolean never becomes false, a missing number never
// becomes 0, and a null string never becomes "".
// totalAddresses, totalAnnounced, and size use BigCount so a 128-bit IPv6
// count is kept exactly and is never replaced with 0.
// Unknown keys are kept on Extra, including nested objects. The original JSON
// is kept on Raw.

// IsoAdminLanguage is one ISO 639 administrative language.
type IsoAdminLanguage struct {
	IsoAlpha3  *string                    `json:"isoAlpha3"`
	IsoAlpha2  *string                    `json:"isoAlpha2"`
	IsoName    *string                    `json:"isoName"`
	NativeName *string                    `json:"nativeName"`
	Raw        json.RawMessage            `json:"-"`
	Extra      map[string]json.RawMessage `json:"-"`
}

// Currency holds the currency attached to a country.
type Currency struct {
	NumericCode *int64                     `json:"numericCode"`
	Code        *string                    `json:"code"`
	Name        *string                    `json:"name"`
	MinorUnits  *int64                     `json:"minorUnits"`
	Raw         json.RawMessage            `json:"-"`
	Extra       map[string]json.RawMessage `json:"-"`
}

// WBClassification is a World Bank region or income level.
type WBClassification struct {
	ID       *string                    `json:"id"`
	Iso2Code *string                    `json:"iso2Code"`
	Value    *string                    `json:"value"`
	Raw      json.RawMessage            `json:"-"`
	Extra    map[string]json.RawMessage `json:"-"`
}

// Country is the country object shared by geolocation, country, and phone responses.
type Country struct {
	IsoAlpha2         *string                    `json:"isoAlpha2"`
	IsoAlpha3         *string                    `json:"isoAlpha3"`
	M49Code           *int64                     `json:"m49Code"`
	Name              *string                    `json:"name"`
	IsoName           *string                    `json:"isoName"`
	IsoNameFull       *string                    `json:"isoNameFull"`
	IsoAdminLanguages []IsoAdminLanguage         `json:"isoAdminLanguages"`
	UnRegion          *string                    `json:"unRegion"`
	Currency          Currency                   `json:"currency"`
	WBRegion          WBClassification           `json:"wbRegion"`
	WBIncomeLevel     WBClassification           `json:"wbIncomeLevel"`
	CallingCode       *string                    `json:"callingCode"`
	CountryFlagEmoji  *string                    `json:"countryFlagEmoji"`
	WikidataID        *string                    `json:"wikidataId"`
	GeonameID         *int64                     `json:"geonameId"`
	IsIndependent     *bool                      `json:"isIndependent"`
	Raw               json.RawMessage            `json:"-"`
	Extra             map[string]json.RawMessage `json:"-"`
}

// CountryInfo is a compatibility name for Country.
//
// Deprecated: use Country.
type CountryInfo = Country

// Fips holds US FIPS place codes when the API supplies them.
type Fips struct {
	State             *string                    `json:"state"`
	County            *string                    `json:"county"`
	CountySubdivision *string                    `json:"countySubdivision"`
	Place             *string                    `json:"place"`
	Raw               json.RawMessage            `json:"-"`
	Extra             map[string]json.RawMessage `json:"-"`
}

// TimeZone is a timezone payload. Timezone endpoints return it at the top level.
type TimeZone struct {
	IANATimeID             *string                    `json:"ianaTimeId"`
	DisplayName            *string                    `json:"displayName"`
	EffectiveTimeZoneFull  *string                    `json:"effectiveTimeZoneFull"`
	EffectiveTimeZoneShort *string                    `json:"effectiveTimeZoneShort"`
	UTCOffsetSeconds       *int64                     `json:"utcOffsetSeconds"`
	UTCOffset              *string                    `json:"utcOffset"`
	IsDaylightSavingTime   *bool                      `json:"isDaylightSavingTime"`
	LocalTime              *string                    `json:"localTime"`
	UTCTime                *string                    `json:"utcTime"`
	Raw                    json.RawMessage            `json:"-"`
	Extra                  map[string]json.RawMessage `json:"-"`
}

// TimezoneResponse is a compatibility name for TimeZone.
//
// Deprecated: use TimeZone.
type TimezoneResponse = TimeZone

// AdministrativeArea is one level of a locality hierarchy.
type AdministrativeArea struct {
	Name           *string                    `json:"name"`
	Description    *string                    `json:"description"`
	IsoName        *string                    `json:"isoName"`
	Order          *int64                     `json:"order"`
	AdminLevel     *int64                     `json:"adminLevel"`
	IsoCode        *string                    `json:"isoCode"`
	WikidataID     *string                    `json:"wikidataId"`
	GeonameID      *int64                     `json:"geonameId"`
	ChinaAdminCode *string                    `json:"chinaAdminCode"`
	Raw            json.RawMessage            `json:"-"`
	Extra          map[string]json.RawMessage `json:"-"`
}

// LocalityInfo is the administrative and informative hierarchy for a place.
type LocalityInfo struct {
	Administrative []AdministrativeArea       `json:"administrative"`
	Informative    []AdministrativeArea       `json:"informative"`
	Raw            json.RawMessage            `json:"-"`
	Extra          map[string]json.RawMessage `json:"-"`
}

// Location is the place attached to an IP geolocation response.
type Location struct {
	PrincipalSubdivision        *string                    `json:"principalSubdivision"`
	IsoPrincipalSubdivision     *string                    `json:"isoPrincipalSubdivision"`
	IsoPrincipalSubdivisionCode *string                    `json:"isoPrincipalSubdivisionCode"`
	Continent                   *string                    `json:"continent"`
	ContinentCode               *string                    `json:"continentCode"`
	City                        *string                    `json:"city"`
	Locality                    *string                    `json:"localityName"`
	PostCode                    *string                    `json:"postcode"`
	Latitude                    *float64                   `json:"latitude"`
	Longitude                   *float64                   `json:"longitude"`
	PlusCode                    *string                    `json:"plusCode"`
	Fips                        Fips                       `json:"fips"`
	CsdCode                     *string                    `json:"csdCode"`
	TimeZone                    TimeZone                   `json:"timeZone"`
	LocalityInfo                LocalityInfo               `json:"localityInfo"`
	Raw                         json.RawMessage            `json:"-"`
	Extra                       map[string]json.RawMessage `json:"-"`
}

// GeoPoint is one latitude and longitude, used by confidence-area polygons.
type GeoPoint struct {
	Latitude  *float64                   `json:"latitude"`
	Longitude *float64                   `json:"longitude"`
	Raw       json.RawMessage            `json:"-"`
	Extra     map[string]json.RawMessage `json:"-"`
}

// Carrier is an autonomous system that originates or transits a prefix.
// The same shape is used for carriers and via-carriers; fields the API omits stay nil.
type Carrier struct {
	ASN                    *string                    `json:"asn"`
	ASNNumeric             *int64                     `json:"asnNumeric"`
	Organisation           *string                    `json:"organisation"`
	Name                   *string                    `json:"name"`
	Registry               *string                    `json:"registry"`
	RegisteredCountry      *string                    `json:"registeredCountry"`
	RegisteredCountryName  *string                    `json:"registeredCountryName"`
	RegistrationDate       *string                    `json:"registrationDate"`
	RegistrationLastChange *string                    `json:"registrationLastChange"`
	TotalIpv4Addresses     *int64                     `json:"totalIpv4Addresses"`
	TotalIpv4Prefixes      *int64                     `json:"totalIpv4Prefixes"`
	TotalIpv4BogonPrefixes *int64                     `json:"totalIpv4BogonPrefixes"`
	TotalIpv6Prefixes      *int64                     `json:"totalIpv6Prefixes"`
	TotalIpv6BogonPrefixes *int64                     `json:"totalIpv6BogonPrefixes"`
	Rank                   *int64                     `json:"rank"`
	RankText               *string                    `json:"rankText"`
	Raw                    json.RawMessage            `json:"-"`
	Extra                  map[string]json.RawMessage `json:"-"`
}

// NetworkFields are the network properties shared by several responses.
type NetworkFields struct {
	Registry                *string   `json:"registry"`
	RegistryStatus          *string   `json:"registryStatus"`
	RegisteredCountry       *string   `json:"registeredCountry"`
	RegisteredCountryName   *string   `json:"registeredCountryName"`
	Organisation            *string   `json:"organisation"`
	IsReachableGlobally     *bool     `json:"isReachableGlobally"`
	IsBogon                 *bool     `json:"isBogon"`
	BGPPrefix               *string   `json:"bgpPrefix"`
	BGPPrefixNetworkAddress *string   `json:"bgpPrefixNetworkAddress"`
	BGPPrefixLastAddress    *string   `json:"bgpPrefixLastAddress"`
	TotalAddresses          *BigCount `json:"totalAddresses"`
	Carriers                []Carrier `json:"carriers"`
	ViaCarriers             []Carrier `json:"viaCarriers"`
}

// Network is the network object nested under an IP geolocation response.
type Network struct {
	NetworkFields
	Raw   json.RawMessage            `json:"-"`
	Extra map[string]json.RawMessage `json:"-"`
}

// HazardReport is the threat report for an IP address.
// IsAnycast is a nullable boolean. The production API returns it today.
type HazardReport struct {
	IsKnownAsTorServer       *bool                      `json:"isKnownAsTorServer"`
	IsKnownAsVpn             *bool                      `json:"isKnownAsVpn"`
	IsKnownAsProxy           *bool                      `json:"isKnownAsProxy"`
	IsSpamhausDrop           *bool                      `json:"isSpamhausDrop"`
	IsSpamhausEdrop          *bool                      `json:"isSpamhausEdrop"`
	IsSpamhausAsnDrop        *bool                      `json:"isSpamhausAsnDrop"`
	IsBlacklistedUceprotect  *bool                      `json:"isBlacklistedUceprotect"`
	IsBlacklistedBlocklistDe *bool                      `json:"isBlacklistedBlocklistDe"`
	IsKnownAsMailServer      *bool                      `json:"isKnownAsMailServer"`
	MailServerDomain         *string                    `json:"mailServerDomain"`
	IsKnownAsPublicRouter    *bool                      `json:"isKnownAsPublicRouter"`
	IsBogon                  *bool                      `json:"isBogon"`
	IsUnreachable            *bool                      `json:"isUnreachable"`
	HostingLikelihood        *int64                     `json:"hostingLikelihood"`
	IsHostingAsn             *bool                      `json:"isHostingAsn"`
	IsCellular               *bool                      `json:"isCellular"`
	ICloudPrivateRelay       *bool                      `json:"iCloudPrivateRelay"`
	IsAnycast                *bool                      `json:"isAnycast"`
	Raw                      json.RawMessage            `json:"-"`
	Extra                    map[string]json.RawMessage `json:"-"`
}

// UserRisk is a short risk assessment for sign-up and checkout flows.
type UserRisk struct {
	Risk        *string                    `json:"risk"`
	Description *string                    `json:"description"`
	Raw         json.RawMessage            `json:"-"`
	Extra       map[string]json.RawMessage `json:"-"`
}

// UserAgentResponse is the parsed user-agent record.
type UserAgentResponse struct {
	Device           *string                    `json:"device"`
	OS               *string                    `json:"os"`
	UserAgent        *string                    `json:"userAgent"`
	Family           *string                    `json:"family"`
	VersionMajor     *string                    `json:"versionMajor"`
	VersionMinor     *string                    `json:"versionMinor"`
	VersionPatch     *string                    `json:"versionPatch"`
	IsSpider         *bool                      `json:"isSpider"`
	IsMobile         *bool                      `json:"isMobile"`
	UserAgentDisplay *string                    `json:"userAgentDisplay"`
	Raw              json.RawMessage            `json:"-"`
	Extra            map[string]json.RawMessage `json:"-"`
}

type geoCore struct {
	IP                        *string  `json:"ip"`
	LocalityLanguageRequested *string  `json:"localityLanguageRequested"`
	IsReachableGlobally       *bool    `json:"isReachableGlobally"`
	Country                   Country  `json:"country"`
	Location                  Location `json:"location"`
	LastUpdated               *string  `json:"lastUpdated"`
	Network                   Network  `json:"network"`
}

// IpGeolocationResponse is returned by IpGeolocation.Get.
type IpGeolocationResponse struct {
	geoCore
	Raw   json.RawMessage            `json:"-"`
	Extra map[string]json.RawMessage `json:"-"`
}

// IpGeolocationWithConfidenceResponse is returned by GetWithConfidenceArea.
type IpGeolocationWithConfidenceResponse struct {
	geoCore
	Confidence         *string                    `json:"confidence"`
	ConfidenceArea     []GeoPoint                 `json:"confidenceArea"`
	DeploymentExtentKm *int64                     `json:"deploymentExtentKm"`
	Raw                json.RawMessage            `json:"-"`
	Extra              map[string]json.RawMessage `json:"-"`
}

// IpGeolocationFullResponse is returned by GetFull.
type IpGeolocationFullResponse struct {
	geoCore
	Confidence         *string                    `json:"confidence"`
	ConfidenceArea     []GeoPoint                 `json:"confidenceArea"`
	SecurityThreat     *string                    `json:"securityThreat"`
	DeploymentExtentKm *int64                     `json:"deploymentExtentKm"`
	HazardReport       HazardReport               `json:"hazardReport"`
	Raw                json.RawMessage            `json:"-"`
	Extra              map[string]json.RawMessage `json:"-"`
}

// CountryByIPResponse is returned by GetCountryByIp.
type CountryByIPResponse struct {
	IP                        *string                    `json:"ip"`
	LocalityLanguageRequested *string                    `json:"localityLanguageRequested"`
	IsReachableGlobally       *bool                      `json:"isReachableGlobally"`
	Country                   Country                    `json:"country"`
	LastUpdated               *string                    `json:"lastUpdated"`
	Raw                       json.RawMessage            `json:"-"`
	Extra                     map[string]json.RawMessage `json:"-"`
}

// AsnFields are the summary properties shared by ASN responses.
type AsnFields struct {
	ASN                    *string `json:"asn"`
	ASNNumeric             *int64  `json:"asnNumeric"`
	Organisation           *string `json:"organisation"`
	Name                   *string `json:"name"`
	Registry               *string `json:"registry"`
	RegisteredCountry      *string `json:"registeredCountry"`
	RegisteredCountryName  *string `json:"registeredCountryName"`
	RegistrationDate       *string `json:"registrationDate"`
	RegistrationLastChange *string `json:"registrationLastChange"`
	TotalIpv4Addresses     *int64  `json:"totalIpv4Addresses"`
	TotalIpv4Prefixes      *int64  `json:"totalIpv4Prefixes"`
	TotalIpv4BogonPrefixes *int64  `json:"totalIpv4BogonPrefixes"`
	TotalIpv6Prefixes      *int64  `json:"totalIpv6Prefixes"`
	TotalIpv6BogonPrefixes *int64  `json:"totalIpv6BogonPrefixes"`
	Rank                   *int64  `json:"rank"`
	RankText               *string `json:"rankText"`
}

// AsnInfoResponse is returned by GetAsnInfo.
type AsnInfoResponse struct {
	AsnFields
	Raw   json.RawMessage            `json:"-"`
	Extra map[string]json.RawMessage `json:"-"`
}

// AsnPeer is one ASN in a peer, transit, or rank list.
type AsnPeer struct {
	ASN                   *string                    `json:"asn"`
	ASNNumeric            *int64                     `json:"asnNumeric"`
	Organisation          *string                    `json:"organisation"`
	Name                  *string                    `json:"name"`
	Registry              *string                    `json:"registry"`
	RegisteredCountry     *string                    `json:"registeredCountry"`
	RegisteredCountryName *string                    `json:"registeredCountryName"`
	TotalIpv4Addresses    *int64                     `json:"totalIpv4Addresses"`
	Rank                  *int64                     `json:"rank"`
	RankText              *string                    `json:"rankText"`
	Raw                   json.RawMessage            `json:"-"`
	Extra                 map[string]json.RawMessage `json:"-"`
}

// AsnInfoFullResponse is returned by GetAsnInfoFull.
type AsnInfoFullResponse struct {
	AsnFields
	TotalReceivingFrom *int64                     `json:"totalReceivingFrom"`
	ReceivingFrom      []AsnPeer                  `json:"receivingFrom"`
	TotalTransitTo     *int64                     `json:"totalTransitTo"`
	TransitTo          []AsnPeer                  `json:"transitTo"`
	ConfidenceArea     []GeoPoint                 `json:"confidenceArea"`
	Raw                json.RawMessage            `json:"-"`
	Extra              map[string]json.RawMessage `json:"-"`
}

// AsnReceivingFromResponse is returned by GetReceivingFrom.
type AsnReceivingFromResponse struct {
	AsnFields
	TotalReceivingFrom *int64                     `json:"totalReceivingFrom"`
	ReceivingFrom      []AsnPeer                  `json:"receivingFrom"`
	Raw                json.RawMessage            `json:"-"`
	Extra              map[string]json.RawMessage `json:"-"`
}

// AsnPeersResponse is a compatibility name for AsnReceivingFromResponse.
//
// Deprecated: use AsnReceivingFromResponse.
type AsnPeersResponse = AsnReceivingFromResponse

// AsnTransitResponse is returned by GetTransitTo.
type AsnTransitResponse struct {
	AsnFields
	TotalTransitTo *int64                     `json:"totalTransitTo"`
	TransitTo      []AsnPeer                  `json:"transitTo"`
	Raw            json.RawMessage            `json:"-"`
	Extra          map[string]json.RawMessage `json:"-"`
}

// AsnRankListResponse is returned by GetAsnRankList.
type AsnRankListResponse struct {
	Total  *int64                     `json:"total"`
	Offset *int64                     `json:"offset"`
	Batch  *int64                     `json:"batch"`
	ASNs   []AsnPeer                  `json:"asns"`
	Raw    json.RawMessage            `json:"-"`
	Extra  map[string]json.RawMessage `json:"-"`
}

// Prefix is one BGP prefix in a prefixes list.
type Prefix struct {
	BGPPrefix               *string                    `json:"bgpPrefix"`
	BGPPrefixNetworkAddress *string                    `json:"bgpPrefixNetworkAddress"`
	BGPPrefixLastAddress    *string                    `json:"bgpPrefixLastAddress"`
	RegistryStatus          *string                    `json:"registryStatus"`
	IsBogon                 *bool                      `json:"isBogon"`
	IsAnnounced             *bool                      `json:"isAnnounced"`
	Carriers                []Carrier                  `json:"carriers"`
	Raw                     json.RawMessage            `json:"-"`
	Extra                   map[string]json.RawMessage `json:"-"`
}

// BGPPrefix is a compatibility name for Prefix.
//
// Deprecated: use Prefix.
type BGPPrefix = Prefix

// PrefixesListResponse is returned by GetBgpPrefixes.
type PrefixesListResponse struct {
	Total    *int64                     `json:"total"`
	Offset   *int64                     `json:"offset"`
	Batch    *int64                     `json:"batch"`
	Prefixes []Prefix                   `json:"prefixes"`
	Raw      json.RawMessage            `json:"-"`
	Extra    map[string]json.RawMessage `json:"-"`
}

// AddressSpaceRir is one registry inside an IPv4 address-space distribution row.
type AddressSpaceRir struct {
	Name           *string                    `json:"name"`
	TotalAddresses *BigCount                  `json:"totalAddresses"`
	TotalAnnounced *BigCount                  `json:"totalAnnounced"`
	TotalBogon     *int64                     `json:"totalBogon"`
	Raw            json.RawMessage            `json:"-"`
	Extra          map[string]json.RawMessage `json:"-"`
}

// AddressSpaceDistribution is one row of the IPv4 address-space distribution.
type AddressSpaceDistribution struct {
	Name           *string                    `json:"name"`
	TotalAddresses *BigCount                  `json:"totalAddresses"`
	TotalAnnounced *BigCount                  `json:"totalAnnounced"`
	TotalBogon     *int64                     `json:"totalBogon"`
	Rirs           []AddressSpaceRir          `json:"rirs"`
	Raw            json.RawMessage            `json:"-"`
	Extra          map[string]json.RawMessage `json:"-"`
}

// AddressSpaceStatsIpv4 is returned by GetAddressSpaceStatsIpv4.
type AddressSpaceStatsIpv4 struct {
	TotalAddresses        *BigCount                  `json:"totalAddresses"`
	TotalAnnounced        *BigCount                  `json:"totalAnnounced"`
	TotalBogon            *int64                     `json:"totalBogon"`
	Distribution          []AddressSpaceDistribution `json:"distribution"`
	Updated               *string                    `json:"updated"`
	BgpDataTimeStamp      *string                    `json:"bgpDataTimeStamp"`
	RegistryDataTimeStamp *string                    `json:"registryDataTimeStamp"`
	Raw                   json.RawMessage            `json:"-"`
	Extra                 map[string]json.RawMessage `json:"-"`
}

// Subnet is one subnet row inside a network-by-CIDR response.
type Subnet struct {
	StartAddress          *string                    `json:"startAddress"`
	EndAddress            *string                    `json:"endAddress"`
	Organisation          *string                    `json:"organisation"`
	RegisteredCountry     *string                    `json:"registeredCountry"`
	RegisteredCountryName *string                    `json:"registeredCountryName"`
	Raw                   json.RawMessage            `json:"-"`
	Extra                 map[string]json.RawMessage `json:"-"`
}

// CidrListedNetwork is one entry in the networks array of a CIDR lookup.
// Subnets is kept raw because the public schema describes it only as an array.
type CidrListedNetwork struct {
	CIDR           *string         `json:"cidr"`
	Type           *string         `json:"type"`
	DeepCount      *int64          `json:"deepCount"`
	TotalAnnounced *BigCount       `json:"totalAnnounced"`
	Size           *BigCount       `json:"size"`
	BogonsCount    *int64          `json:"bogonsCount"`
	TotalSubnets   *int64          `json:"totalSubnets"`
	Subnets        json.RawMessage `json:"subnets"`
	NetworkFields
	Raw   json.RawMessage            `json:"-"`
	Extra map[string]json.RawMessage `json:"-"`
}

// CidrNetwork is the singular network object of a CIDR lookup.
type CidrNetwork struct {
	NetworkFields
	TotalSubnets *int64                     `json:"totalSubnets"`
	Subnets      []Subnet                   `json:"subnets"`
	Raw          json.RawMessage            `json:"-"`
	Extra        map[string]json.RawMessage `json:"-"`
}

// NetworkByCIDRResponse is returned by GetNetworksByCidr.
type NetworkByCIDRResponse struct {
	CIDR     *string                    `json:"cidr"`
	Parent   *string                    `json:"parent"`
	Networks []CidrListedNetwork        `json:"networks"`
	Network  CidrNetwork                `json:"network"`
	Raw      json.RawMessage            `json:"-"`
	Extra    map[string]json.RawMessage `json:"-"`
}

// NetworkByIPResponse is returned by GetNetworkByIp. Fields are flat.
type NetworkByIPResponse struct {
	IP *string `json:"ip"`
	NetworkFields
	Raw   json.RawMessage            `json:"-"`
	Extra map[string]json.RawMessage `json:"-"`
}

// TorNode is one Tor exit node.
type TorNode struct {
	IP          *string                    `json:"ip"`
	CountryName *string                    `json:"countryName"`
	CountryCode *string                    `json:"countryCode"`
	Carriers    []Carrier                  `json:"carriers"`
	Raw         json.RawMessage            `json:"-"`
	Extra       map[string]json.RawMessage `json:"-"`
}

// TorExitNode is a compatibility name for TorNode.
//
// Deprecated: use TorNode.
type TorExitNode = TorNode

// TorExitNodesResponse is returned by GetTorExitNodes.
type TorExitNodesResponse struct {
	Total  *int64                     `json:"total"`
	Offset *int64                     `json:"offset"`
	Batch  *int64                     `json:"batch"`
	Nodes  []TorNode                  `json:"nodes"`
	Raw    json.RawMessage            `json:"-"`
	Extra  map[string]json.RawMessage `json:"-"`
}

// EmailVerificationResponse is returned by VerifyEmail.
type EmailVerificationResponse struct {
	InputData            *string                    `json:"inputData"`
	IsValid              *bool                      `json:"isValid"`
	IsSyntaxValid        *bool                      `json:"isSyntaxValid"`
	IsMailServerDefined  *bool                      `json:"isMailServerDefined"`
	IsKnownSpammerDomain *bool                      `json:"isKnownSpammerDomain"`
	IsDisposable         *bool                      `json:"isDisposable"`
	Raw                  json.RawMessage            `json:"-"`
	Extra                map[string]json.RawMessage `json:"-"`
}

// PhoneValidationResponse is returned by ValidatePhone and ValidatePhoneByIp.
type PhoneValidationResponse struct {
	IsValid             *bool                      `json:"isValid"`
	E164Format          *string                    `json:"e164Format"`
	InternationalFormat *string                    `json:"internationalFormat"`
	NationalFormat      *string                    `json:"nationalFormat"`
	Location            *string                    `json:"location"`
	LineType            *string                    `json:"lineType"`
	Country             Country                    `json:"country"`
	Raw                 json.RawMessage            `json:"-"`
	Extra               map[string]json.RawMessage `json:"-"`
}

// IpGeolocationWithConfidenceAreaResponse is a compatibility name for
// IpGeolocationWithConfidenceResponse.
//
// Deprecated: use IpGeolocationWithConfidenceResponse.
type IpGeolocationWithConfidenceAreaResponse = IpGeolocationWithConfidenceResponse

// PhoneValidationByIPResponse is a compatibility name for PhoneValidationResponse.
//
// Deprecated: use PhoneValidationResponse.
type PhoneValidationByIPResponse = PhoneValidationResponse

// ReverseGeocodeResponse is returned by ReverseGeocode.
type ReverseGeocodeResponse struct {
	Latitude                  *float64                   `json:"latitude"`
	Longitude                 *float64                   `json:"longitude"`
	LocalityLanguageRequested *string                    `json:"localityLanguageRequested"`
	Continent                 *string                    `json:"continent"`
	ContinentCode             *string                    `json:"continentCode"`
	CountryName               *string                    `json:"countryName"`
	CountryCode               *string                    `json:"countryCode"`
	PrincipalSubdivision      *string                    `json:"principalSubdivision"`
	PrincipalSubdivisionCode  *string                    `json:"principalSubdivisionCode"`
	City                      *string                    `json:"city"`
	Locality                  *string                    `json:"locality"`
	Postcode                  *string                    `json:"postcode"`
	PlusCode                  *string                    `json:"plusCode"`
	Fips                      Fips                       `json:"fips"`
	CsdCode                   *string                    `json:"csdCode"`
	LocalityInfo              LocalityInfo               `json:"localityInfo"`
	Raw                       json.RawMessage            `json:"-"`
	Extra                     map[string]json.RawMessage `json:"-"`
}

// ReverseGeocodeWithTimezoneResponse is returned by ReverseGeocodeWithTimezone.
type ReverseGeocodeWithTimezoneResponse struct {
	Latitude                  *float64                   `json:"latitude"`
	Longitude                 *float64                   `json:"longitude"`
	LocalityLanguageRequested *string                    `json:"localityLanguageRequested"`
	Continent                 *string                    `json:"continent"`
	ContinentCode             *string                    `json:"continentCode"`
	CountryName               *string                    `json:"countryName"`
	CountryCode               *string                    `json:"countryCode"`
	PrincipalSubdivision      *string                    `json:"principalSubdivision"`
	PrincipalSubdivisionCode  *string                    `json:"principalSubdivisionCode"`
	City                      *string                    `json:"city"`
	Locality                  *string                    `json:"locality"`
	Postcode                  *string                    `json:"postcode"`
	PlusCode                  *string                    `json:"plusCode"`
	Fips                      Fips                       `json:"fips"`
	CsdCode                   *string                    `json:"csdCode"`
	LocalityInfo              LocalityInfo               `json:"localityInfo"`
	TimeZone                  TimeZone                   `json:"timeZone"`
	Raw                       json.RawMessage            `json:"-"`
	Extra                     map[string]json.RawMessage `json:"-"`
}
