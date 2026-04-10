package bigdatacloud

// ReverseGeocodeResponse is returned by ReverseGeocode.
type ReverseGeocodeResponse struct {
	Latitude                 float64      `json:"latitude"`
	Longitude                float64      `json:"longitude"`
	PlusCode                 string       `json:"plusCode"`
	City                     string       `json:"city"`
	Locality                 string       `json:"localityName"`
	Postcode                 string       `json:"postcode"`
	PrincipalSubdivision     string       `json:"principalSubdivision"`
	PrincipalSubdivisionCode string       `json:"principalSubdivisionCode"`
	CountryName              string       `json:"countryName"`
	CountryCode              string       `json:"countryCode"`
	Continent                string       `json:"continent"`
	ContinentCode            string       `json:"continentCode"`
	IsEuropeanUnion          bool         `json:"isEuropeanUnion"`
	LocalityInfo             LocalityInfo `json:"localityInfo"`
}

// ReverseGeocodeWithTimezoneResponse is returned by ReverseGeocodeWithTimezone.
type ReverseGeocodeWithTimezoneResponse struct {
	Latitude                 float64          `json:"latitude"`
	Longitude                float64          `json:"longitude"`
	PlusCode                 string           `json:"plusCode"`
	City                     string           `json:"city"`
	Locality                 string           `json:"localityName"`
	Postcode                 string           `json:"postcode"`
	PrincipalSubdivision     string           `json:"principalSubdivision"`
	PrincipalSubdivisionCode string           `json:"principalSubdivisionCode"`
	CountryName              string           `json:"countryName"`
	CountryCode              string           `json:"countryCode"`
	Continent                string           `json:"continent"`
	ContinentCode            string           `json:"continentCode"`
	IsEuropeanUnion          bool             `json:"isEuropeanUnion"`
	LocalityInfo             LocalityInfo     `json:"localityInfo"`
	TimeZone                 TimezoneResponse `json:"timeZone"`
}
