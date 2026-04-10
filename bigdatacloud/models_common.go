// Package bigdatacloud provides the official Go client for BigDataCloud APIs.
package bigdatacloud

// GeoPoint is a latitude/longitude coordinate used in confidence area polygons.
type GeoPoint struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// LatLng includes coordinates and a Plus Code.
type LatLng struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	PlusCode  string  `json:"plusCode"`
}

// Currency holds ISO currency information.
type Currency struct {
	NumericCode int    `json:"numericCode"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	IsoName     string `json:"isoName"`
}

// WBClassification is a World Bank region or income level classification.
type WBClassification struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

// IsoAdminLanguage represents an ISO 639 language code.
type IsoAdminLanguage struct {
	IsoAlpha3  string `json:"isoAlpha3"`
	IsoAlpha2  string `json:"isoAlpha2"`
	IsoName    string `json:"isoName"`
	NativeName string `json:"nativeName"`
}

// CountryInfo holds detailed information about a country.
type CountryInfo struct {
	IsoAlpha2            string             `json:"isoAlpha2"`
	IsoAlpha3            string             `json:"isoAlpha3"`
	M49Code              int                `json:"m49Code"`
	Name                 string             `json:"name"`
	IsoName              string             `json:"isoName"`
	IsoNameFull          string             `json:"isoNameFull"`
	IsoAdminLanguages    []IsoAdminLanguage `json:"isoAdminLanguages"`
	UnRegion             string             `json:"unRegion"`
	Currency             Currency           `json:"currency"`
	WBRegion             WBClassification   `json:"wbRegion"`
	WBIncomeLevel        WBClassification   `json:"wbIncomeLevel"`
	CallingCode          string             `json:"callingCode"`
	CountryFlagEmoji     string             `json:"countryFlagEmoji"`
	CountryFlagEmojiCode string             `json:"countryFlagEmojiUnicode"`
}

// Location holds city/locality details returned by geolocation endpoints.
type Location struct {
	Continent                    string `json:"continent"`
	ContinentCode                string `json:"continentCode"`
	IsEuropeanUnion              bool   `json:"isEuropeanUnion"`
	City                         string `json:"city"`
	Locality                     string `json:"localityName"`
	PostCode                     string `json:"postcode"`
	PlusCode                     string `json:"plusCode"`
	PrincipalSubdivision         string `json:"principalSubdivision"`
	PrincipalSubdivisionCode     string `json:"principalSubdivisionCode"`
	CountryName                  string `json:"countryName"`
	CountryCode                  string `json:"countryCode"`
}

// LocalityInfo holds the full administrative hierarchy for a location.
type LocalityInfo struct {
	Administrative []AdministrativeArea `json:"administrative"`
	Informative    []AdministrativeArea `json:"informative"`
}

// AdministrativeArea is one level of the administrative hierarchy.
type AdministrativeArea struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	IsoName         string `json:"isoName"`
	IsoCode         string `json:"isoCode"`
	WikidataID      string `json:"wikidataId"`
	GeonameID       int    `json:"geonameId"`
	AdminLevel      int    `json:"adminLevel"`
	Order           int    `json:"order"`
}

// Network holds network/carrier information for an IP.
type Network struct {
	Registry             string    `json:"registry"`
	RegistryStatus       string    `json:"registryStatus"`
	RegisteredCountry    string    `json:"registeredCountry"`
	RegisteredCountryName string   `json:"registeredCountryName"`
	Organisation         string    `json:"organisation"`
	BGPPrefix            string    `json:"bgpPrefix"`
	ASN                  string    `json:"asn"`
	IsBogon              bool      `json:"isBogon"`
	Carriers             []Carrier `json:"carriers"`
}

// Carrier is an ASN/organisation that carries traffic for an IP.
type Carrier struct {
	ASN          string `json:"asn"`
	ASNNumeric   int    `json:"asnNumeric"`
	Organisation string `json:"organisation"`
}
