package bigdatacloud

// AsnInfoResponse is returned by GetASNInfo (short form, from ip-geolocation package).
type AsnInfoResponse struct {
	ASN                string `json:"asn"`
	ASNNumeric         int    `json:"asnNumeric"`
	Organisation       string `json:"organisation"`
	Name               string `json:"name"`
	Registry           string `json:"registry"`
	RegisteredCountry  string `json:"registeredCountry"`
	Rank               int    `json:"rank"`
	RankText           string `json:"rankText"`
	TotalIPv4Addresses int64  `json:"totalIpv4Addresses"`
	TotalIPv4Prefixes  int    `json:"totalIpv4Prefixes"`
	TotalIPv6Prefixes  int    `json:"totalIpv6Prefixes"`
}

// AsnInfoFullResponse is returned by GetASNInfoFull (network-engineering package).
type AsnInfoFullResponse struct {
	ASN                  string       `json:"asn"`
	ASNNumeric           int          `json:"asnNumeric"`
	Organisation         string       `json:"organisation"`
	Name                 string       `json:"name"`
	Registry             string       `json:"registry"`
	RegisteredCountry    string       `json:"registeredCountry"`
	Rank                 int          `json:"rank"`
	RankText             string       `json:"rankText"`
	TotalIPv4Addresses   int64        `json:"totalIpv4Addresses"`
	TotalIPv4Prefixes    int          `json:"totalIpv4Prefixes"`
	TotalIPv6Prefixes    int          `json:"totalIpv6Prefixes"`
	TotalReceivingFrom   int          `json:"totalReceivingFrom"`
	TotalTransitTo       int          `json:"totalTransitTo"`
	ReceivingFrom        []AsnPeer    `json:"receivingFrom"`
	TransitTo            []AsnPeer    `json:"transitTo"`
	ConfidenceArea       []GeoPoint   `json:"confidenceArea"`
}

// AsnPeer is an upstream or downstream ASN relationship.
type AsnPeer struct {
	ASN               string `json:"asn"`
	ASNNumeric        int    `json:"asnNumeric"`
	Organisation      string `json:"organisation"`
	RegisteredCountry string `json:"registeredCountry"`
	Rank              int    `json:"rank"`
	RankText          string `json:"rankText"`
}

// AsnPeersResponse is returned by GetReceivingFrom.
type AsnPeersResponse struct {
	ASN                string    `json:"asn"`
	TotalReceivingFrom int       `json:"totalReceivingFrom"`
	ReceivingFrom      []AsnPeer `json:"receivingFrom"`
}

// AsnTransitResponse is returned by GetTransitTo.
type AsnTransitResponse struct {
	ASN            string    `json:"asn"`
	TotalTransitTo int       `json:"totalTransitTo"`
	TransitTo      []AsnPeer `json:"transitTo"`
}

// BGPPrefix holds information about a single BGP prefix.
type BGPPrefix struct {
	BGPPrefix              string `json:"bgpPrefix"`
	BGPPrefixNetworkAddress string `json:"bgpPrefixNetworkAddress"`
	BGPPrefixLastAddress   string `json:"bgpPrefixLastAddress"`
	TotalAddresses         int64  `json:"totalAddresses"`
	AllocationDate         string `json:"allocationDate"`
	IsBogon                bool   `json:"isBogon"`
}

// PrefixesListResponse is returned by GetBGPPrefixes.
type PrefixesListResponse struct {
	ASN      string      `json:"asn"`
	Total    int         `json:"total"`
	Prefixes []BGPPrefix `json:"prefixes"`
}

// NetworkByCIDRResponse is returned by GetNetworksByCIDR.
type NetworkByCIDRResponse struct {
	CIDR    string   `json:"cidr"`
	Parent  string   `json:"parent"`
	Network *Network `json:"network"`
}

// NetworkByIPResponse is returned by GetNetworkByIP.
// Fields are returned flat (not nested under a network object).
type NetworkByIPResponse struct {
	IP                   string    `json:"ip"`
	Registry             string    `json:"registry"`
	RegistryStatus       string    `json:"registryStatus"`
	RegisteredCountry    string    `json:"registeredCountry"`
	RegisteredCountryName string   `json:"registeredCountryName"`
	Organisation         string    `json:"organisation"`
	IsReachableGlobally  bool      `json:"isReachableGlobally"`
	IsBogon              bool      `json:"isBogon"`
	BGPPrefix            string    `json:"bgpPrefix"`
	BGPPrefixNetworkAddress string  `json:"bgpPrefixNetworkAddress"`
	BGPPrefixLastAddress string    `json:"bgpPrefixLastAddress"`
	TotalAddresses       int64     `json:"totalAddresses"`
	Carriers             []Carrier `json:"carriers"`
}

// AsnRankEntry is one ASN in the ranked list.
type AsnRankEntry struct {
	ASN                string `json:"asn"`
	ASNNumeric         int    `json:"asnNumeric"`
	Organisation       string `json:"organisation"`
	RegisteredCountry  string `json:"registeredCountry"`
	Rank               int    `json:"rank"`
	RankText           string `json:"rankText"`
	TotalIPv4Addresses int64  `json:"totalIpv4Addresses"`
}

// AsnRankListResponse is returned by GetASNRankList.
type AsnRankListResponse struct {
	Total int            `json:"total"`
	ASNs  []AsnRankEntry `json:"asns"`
}

// TorExitNode is a single active Tor exit node.
type TorExitNode struct {
	IP          string `json:"ip"`
	CountryCode string `json:"countryCode"`
	CountryName string `json:"countryName"`
	ASN         string `json:"asn"`
	Organisation string `json:"organisation"`
}

// TorExitNodesResponse is returned by GetTorExitNodes.
type TorExitNodesResponse struct {
	Total int           `json:"total"`
	Nodes []TorExitNode `json:"nodes"`
}
