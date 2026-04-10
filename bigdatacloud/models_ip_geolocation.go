package bigdatacloud

// IpGeolocationResponse is returned by GetIPGeolocation.
type IpGeolocationResponse struct {
	IP          string      `json:"ip"`
	Country     CountryInfo `json:"country"`
	Location    Location    `json:"location"`
	Network     Network     `json:"network"`
	LastUpdated string      `json:"lastUpdated"`
}

// IpGeolocationWithConfidenceAreaResponse is returned by GetIPGeolocationWithConfidenceArea.
type IpGeolocationWithConfidenceAreaResponse struct {
	IP             string      `json:"ip"`
	Country        CountryInfo `json:"country"`
	Location       Location    `json:"location"`
	Network        Network     `json:"network"`
	Confidence     string      `json:"confidence"`
	ConfidenceArea []GeoPoint  `json:"confidenceArea"`
	LastUpdated    string      `json:"lastUpdated"`
}

// IpGeolocationFullResponse is returned by GetIPGeolocationFull.
type IpGeolocationFullResponse struct {
	IP             string        `json:"ip"`
	Country        CountryInfo   `json:"country"`
	Location       Location      `json:"location"`
	Network        Network       `json:"network"`
	Confidence     string        `json:"confidence"`
	ConfidenceArea []GeoPoint    `json:"confidenceArea"`
	SecurityThreat string        `json:"securityThreat"`
	HazardReport   HazardReport  `json:"hazardReport"`
	LastUpdated    string        `json:"lastUpdated"`
}

// HazardReport holds threat/risk flags for an IP address.
type HazardReport struct {
	IsKnownAsTorServer          bool    `json:"isKnownAsTorServer"`
	IsKnownAsVpn                bool    `json:"isKnownAsVpn"`
	IsKnownAsProxy              bool    `json:"isKnownAsProxy"`
	IsKnownAsDatacenter         bool    `json:"isKnownAsDatacenter"`
	IsKnownAsBot                bool    `json:"isKnownAsBot"`
	IsSpamhausDrop              bool    `json:"isSpamhausDrop"`
	IsSpamhausEdrop             bool    `json:"isSpamhausEdrop"`
	IsSpamhausAsnDrop           bool    `json:"isSpamhausAsnDrop"`
	IsBlacklistedUceprotect     bool    `json:"isBlacklistedUceprotect"`
	IsBlacklistedBlocklistDe    bool    `json:"isBlacklistedBlocklistDe"`
	IsBlacklistedAaTools        bool    `json:"isBlacklistedAaTools"`
	HostingLikelihood           int     `json:"hostingLikelihood"`
	IsHostingAsn                bool    `json:"isHostingAsn"`
	IsCellular                  bool    `json:"isCellular"`
	SecurityThreat              string  `json:"securityThreat"`
	UserRisk                    UserRisk `json:"userRisk"`
}

// UserRisk holds a simple risk score suitable for e-commerce/sign-up flows.
type UserRisk struct {
	Risk        string `json:"risk"`
	Description string `json:"description"`
}

// CountryByIPResponse is returned by GetCountryByIP.
type CountryByIPResponse struct {
	IP      string      `json:"ip"`
	Country CountryInfo `json:"country"`
}

// UserAgentResponse is returned by ParseUserAgent.
type UserAgentResponse struct {
	UserAgentRaw     string `json:"userAgentRaw"`
	UserAgentDisplay string `json:"userAgentDisplay"`
	UserAgent        string `json:"userAgent"`
	Device           string `json:"device"`
	OS               string `json:"os"`
	IsMobile         bool   `json:"isMobile"`
	IsSpider         bool   `json:"isSpider"`
}

// TimezoneResponse is returned by timezone endpoints.
type TimezoneResponse struct {
	IANATimeID           string `json:"ianaTimeId"`
	DisplayName          string `json:"displayName"`
	UTCOffset            string `json:"utcOffset"`
	UTCOffsetSeconds     int    `json:"utcOffsetSeconds"`
	IsDaylightSavingTime bool   `json:"isDaylightSavingTime"`
	LocalTime            string `json:"localTime"`
}
