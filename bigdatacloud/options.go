package bigdatacloud

import (
	"math"
	"strconv"
	"strings"
)

// LanguageOptions sets the optional localityLanguage parameter.
// Nil, or an empty LocalityLanguage, omits it so the server can apply its default.
type LanguageOptions struct {
	LocalityLanguage string
}

// UtcOptions sets the optional utcReference parameter (Unix seconds).
// A nil pointer omits it. The server default is 0.
type UtcOptions struct {
	UtcReference *int64
}

// AsnFullOptions are the optional parameters for GetAsnInfoFull.
type AsnFullOptions struct {
	LocalityLanguage string
	// PeersCap limits the embedded peer lists. Nil omits it. The maximum is 50.
	PeersCap *int64
}

// PeerPageOptions are the parameters for the required-paging ASN endpoints.
// Nil BatchSize defaults to 10 and nil Offset defaults to 0. Both are sent.
// BatchSize must be from 1 to 50 when set.
type PeerPageOptions struct {
	BatchSize        *int64
	Offset           *int64
	LocalityLanguage string
}

// RankListOptions are the optional parameters for GetAsnRankList.
// Unset values are omitted. The server defaults are batchSize 10, offset 0,
// sort rank, and order asc. BatchSize must be from 1 to 1000 when set.
type RankListOptions struct {
	BatchSize        *int64
	Offset           *int64
	Sort             string
	Order            string
	LocalityLanguage string
}

// BgpPrefixOptions are the optional parameters for GetBgpPrefixes.
// Unset values are omitted. BatchSize must be from 1 to 1000 when set.
type BgpPrefixOptions struct {
	BogonsOnly       *bool
	BatchSize        *int64
	Offset           *int64
	Sort             string
	Order            string
	Asn              string
	LocalityLanguage string
	IsV4             *bool
}

// CidrOptions are the optional parameters for GetNetworksByCidr.
// SubnetsBatchSize must be from 1 to 20 when set.
type CidrOptions struct {
	DepthLimit       *int64
	LocalityLanguage string
	SubnetsBatchSize *int64
	SubnetsOffset    *int64
}

// TorListOptions are the optional parameters for GetTorExitNodes.
// BatchSize must be from 1 to 1000 when set.
type TorListOptions struct {
	BatchSize        *int64
	Offset           *int64
	Sort             string
	Order            string
	LocalityLanguage string
}

// PhoneByIPOptions are the optional parameters for ValidatePhoneByIp.
// An empty IP is omitted, and the server then uses the caller's address.
// Pass the end user's address when the call is made from your own server.
type PhoneByIPOptions struct {
	IP               string
	LocalityLanguage string
}

type query map[string]string

func (q query) str(key, value string) {
	if value != "" {
		q[key] = value
	}
}

func (q query) i64(key string, value *int64) {
	if value != nil {
		q[key] = strconv.FormatInt(*value, 10)
	}
}

func (q query) boolean(key string, value *bool) {
	if value != nil {
		q[key] = strconv.FormatBool(*value)
	}
}

func (q query) language(opts *LanguageOptions) {
	if opts != nil {
		q.str("localityLanguage", opts.LocalityLanguage)
	}
}

func requireText(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return configErr(name + " must not be empty")
	}
	return nil
}

func requireCoords(latitude, longitude float64) error {
	if math.IsNaN(latitude) || math.IsNaN(longitude) || math.IsInf(latitude, 0) || math.IsInf(longitude, 0) {
		return configErr("latitude and longitude must be finite numbers")
	}
	if latitude < -90 || latitude > 90 {
		return configErr("latitude must be between -90 and 90")
	}
	if longitude < -180 || longitude > 180 {
		return configErr("longitude must be between -180 and 180")
	}
	return nil
}

func formatCoord(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func checkRange(name string, value *int64, min, max int64) error {
	if value == nil {
		return nil
	}
	if *value < min || *value > max {
		return configErr(name + " must be between " + strconv.FormatInt(min, 10) + " and " + strconv.FormatInt(max, 10))
	}
	return nil
}

func defaultInt(value *int64, fallback int64) *int64 {
	if value != nil {
		return value
	}
	v := fallback
	return &v
}

func checkOffset(value *int64) error {
	if value != nil && *value < 0 {
		return configErr("offset must be zero or greater")
	}
	return nil
}
