package bigdatacloud

import (
	"context"
	"encoding/json"
	"math/big"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func readFixture(t *testing.T, id string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "testdata", "fixtures", id+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestEndpoints_WireAndFixtures(t *testing.T) {
	ctx := context.Background()
	lang := &LanguageOptions{LocalityLanguage: "en"}
	ref := int64(1_700_000_000)
	utc := &UtcOptions{UtcReference: &ref}
	batch10 := int64(10)
	batch25 := int64(25)
	offset2 := int64(2)
	peers := int64(5)
	depth := int64(2)
	subBatch := int64(20)
	subOff := int64(3)
	bogons := true
	isV4 := false

	type ep struct {
		id       string
		path     string
		all      func(*Client) error
		bare     func(*Client) error
		allWant  url.Values
		bareWant url.Values
	}
	cases := []ep{
		{
			id: "ip-geolocation", path: "/data/ip-geolocation",
			all:      func(c *Client) error { _, err := c.IpGeolocation.Get(ctx, ExampleIP, lang); return err },
			bare:     func(c *Client) error { _, err := c.IpGeolocation.Get(ctx, "", nil); return err },
			allWant:  url.Values{"ip": {ExampleIP}, "localityLanguage": {"en"}},
			bareWant: url.Values{},
		},
		{
			id: "ip-geolocation-full", path: "/data/ip-geolocation-full",
			all:      func(c *Client) error { _, err := c.IpGeolocation.GetFull(ctx, ExampleIP, lang); return err },
			bare:     func(c *Client) error { _, err := c.IpGeolocation.GetFull(ctx, "", nil); return err },
			allWant:  url.Values{"ip": {ExampleIP}, "localityLanguage": {"en"}},
			bareWant: url.Values{},
		},
		{
			id: "ip-geolocation-with-confidence", path: "/data/ip-geolocation-with-confidence",
			all: func(c *Client) error {
				_, err := c.IpGeolocation.GetWithConfidenceArea(ctx, ExampleIP, lang)
				return err
			},
			bare:     func(c *Client) error { _, err := c.IpGeolocation.GetWithConfidenceArea(ctx, "", nil); return err },
			allWant:  url.Values{"ip": {ExampleIP}, "localityLanguage": {"en"}},
			bareWant: url.Values{},
		},
		{
			id: "country-by-ip", path: "/data/country-by-ip",
			all:      func(c *Client) error { _, err := c.IpGeolocation.GetCountryByIp(ctx, ExampleIP, lang); return err },
			bare:     func(c *Client) error { _, err := c.IpGeolocation.GetCountryByIp(ctx, "", nil); return err },
			allWant:  url.Values{"ip": {ExampleIP}, "localityLanguage": {"en"}},
			bareWant: url.Values{},
		},
		{
			id: "country-info", path: "/data/country-info",
			all: func(c *Client) error {
				_, err := c.IpGeolocation.GetCountryInfo(ctx, ExampleCountryCode, lang)
				return err
			},
			bare: func(c *Client) error {
				_, err := c.IpGeolocation.GetCountryInfo(ctx, ExampleCountryCode, nil)
				return err
			},
			allWant:  url.Values{"code": {ExampleCountryCode}, "localityLanguage": {"en"}},
			bareWant: url.Values{"code": {ExampleCountryCode}},
		},
		{
			id: "hazard-report", path: "/data/hazard-report",
			all:      func(c *Client) error { _, err := c.IpGeolocation.GetHazardReport(ctx, ExampleIP); return err },
			bare:     func(c *Client) error { _, err := c.IpGeolocation.GetHazardReport(ctx, ""); return err },
			allWant:  url.Values{"ip": {ExampleIP}},
			bareWant: url.Values{},
		},
		{
			id: "user-risk", path: "/data/user-risk",
			all:      func(c *Client) error { _, err := c.IpGeolocation.GetUserRisk(ctx, ExampleIP); return err },
			bare:     func(c *Client) error { _, err := c.IpGeolocation.GetUserRisk(ctx, ""); return err },
			allWant:  url.Values{"ip": {ExampleIP}},
			bareWant: url.Values{},
		},
		{
			id: "network-by-ip", path: "/data/network-by-ip",
			all:      func(c *Client) error { _, err := c.IpGeolocation.GetNetworkByIp(ctx, ExampleIP, lang); return err },
			bare:     func(c *Client) error { _, err := c.IpGeolocation.GetNetworkByIp(ctx, "", nil); return err },
			allWant:  url.Values{"ip": {ExampleIP}, "localityLanguage": {"en"}},
			bareWant: url.Values{},
		},
		{
			id: "timezone-by-ip", path: "/data/timezone-by-ip",
			all:      func(c *Client) error { _, err := c.IpGeolocation.GetTimezoneByIp(ctx, ExampleIP, utc); return err },
			bare:     func(c *Client) error { _, err := c.IpGeolocation.GetTimezoneByIp(ctx, "", nil); return err },
			allWant:  url.Values{"ip": {ExampleIP}, "utcReference": {"1700000000"}},
			bareWant: url.Values{},
		},
		{
			id: "timezone-info", path: "/data/timezone-info",
			all: func(c *Client) error {
				_, err := c.IpGeolocation.GetTimezoneByIanaId(ctx, ExampleTimeZone, utc)
				return err
			},
			bare: func(c *Client) error {
				_, err := c.IpGeolocation.GetTimezoneByIanaId(ctx, ExampleTimeZone, nil)
				return err
			},
			allWant:  url.Values{"timeZoneId": {ExampleTimeZone}, "utcReference": {"1700000000"}},
			bareWant: url.Values{"timeZoneId": {ExampleTimeZone}},
		},
		{
			id: "user-agent-info", path: "/data/user-agent-info",
			all: func(c *Client) error {
				_, err := c.IpGeolocation.ParseUserAgent(ctx, "ExampleBrowser/1.0")
				return err
			},
			allWant: url.Values{"userAgentRaw": {"ExampleBrowser/1.0"}},
		},
		{
			id: "asn-info", path: "/data/asn-info",
			all:      func(c *Client) error { _, err := c.IpGeolocation.GetAsnInfo(ctx, ExampleASN, lang); return err },
			bare:     func(c *Client) error { _, err := c.IpGeolocation.GetAsnInfo(ctx, ExampleASN, nil); return err },
			allWant:  url.Values{"asn": {ExampleASN}, "localityLanguage": {"en"}},
			bareWant: url.Values{"asn": {ExampleASN}},
		},
		{
			id: "asn-info-full", path: "/data/asn-info-full",
			all: func(c *Client) error {
				_, err := c.NetworkEngineering.GetAsnInfoFull(ctx, ExampleASN, &AsnFullOptions{LocalityLanguage: "en", PeersCap: &peers})
				return err
			},
			bare: func(c *Client) error {
				_, err := c.NetworkEngineering.GetAsnInfoFull(ctx, ExampleASN, nil)
				return err
			},
			allWant:  url.Values{"asn": {ExampleASN}, "localityLanguage": {"en"}, "peersCap": {"5"}},
			bareWant: url.Values{"asn": {ExampleASN}},
		},
		{
			id: "asn-info-receiving-from", path: "/data/asn-info-receiving-from",
			all: func(c *Client) error {
				_, err := c.NetworkEngineering.GetReceivingFrom(ctx, ExampleASN, &PeerPageOptions{BatchSize: &batch25, Offset: &offset2, LocalityLanguage: "en"})
				return err
			},
			bare: func(c *Client) error {
				_, err := c.NetworkEngineering.GetReceivingFrom(ctx, ExampleASN, nil)
				return err
			},
			allWant:  url.Values{"asn": {ExampleASN}, "batchSize": {"25"}, "offset": {"2"}, "localityLanguage": {"en"}},
			bareWant: url.Values{"asn": {ExampleASN}, "batchSize": {"10"}, "offset": {"0"}},
		},
		{
			id: "asn-info-transit-to", path: "/data/asn-info-transit-to",
			all: func(c *Client) error {
				_, err := c.NetworkEngineering.GetTransitTo(ctx, ExampleASN, &PeerPageOptions{BatchSize: &batch10, Offset: &offset2, LocalityLanguage: "en"})
				return err
			},
			bare:     func(c *Client) error { _, err := c.NetworkEngineering.GetTransitTo(ctx, ExampleASN, nil); return err },
			allWant:  url.Values{"asn": {ExampleASN}, "batchSize": {"10"}, "offset": {"2"}, "localityLanguage": {"en"}},
			bareWant: url.Values{"asn": {ExampleASN}, "batchSize": {"10"}, "offset": {"0"}},
		},
		{
			id: "asn-rank-list", path: "/data/asn-rank-list",
			all: func(c *Client) error {
				_, err := c.NetworkEngineering.GetAsnRankList(ctx, &RankListOptions{BatchSize: &batch25, Offset: &offset2, Sort: "asn", Order: "desc", LocalityLanguage: "en"})
				return err
			},
			bare:     func(c *Client) error { _, err := c.NetworkEngineering.GetAsnRankList(ctx, nil); return err },
			allWant:  url.Values{"batchSize": {"25"}, "offset": {"2"}, "sort": {"asn"}, "order": {"desc"}, "localityLanguage": {"en"}},
			bareWant: url.Values{},
		},
		{
			id: "prefixes-list", path: "/data/prefixes-list",
			all: func(c *Client) error {
				_, err := c.NetworkEngineering.GetBgpPrefixes(ctx, &BgpPrefixOptions{
					BogonsOnly: &bogons, BatchSize: &batch25, Offset: &offset2, Sort: "bgpPrefix",
					Order: "desc", Asn: ExampleASN, LocalityLanguage: "en", IsV4: &isV4,
				})
				return err
			},
			bare: func(c *Client) error { _, err := c.NetworkEngineering.GetBgpPrefixes(ctx, nil); return err },
			allWant: url.Values{
				"bogonsOnly": {"true"}, "batchSize": {"25"}, "offset": {"2"}, "sort": {"bgpPrefix"},
				"order": {"desc"}, "asn": {ExampleASN}, "localityLanguage": {"en"}, "isv4": {"false"},
			},
			bareWant: url.Values{},
		},
		{
			id: "address-space-stats-ipv4", path: "/data/address-space-stats-ipv4",
			all:     func(c *Client) error { _, err := c.NetworkEngineering.GetAddressSpaceStatsIpv4(ctx); return err },
			allWant: url.Values{},
		},
		{
			id: "network-by-cidr", path: "/data/network-by-cidr",
			all: func(c *Client) error {
				_, err := c.NetworkEngineering.GetNetworksByCidr(ctx, ExampleCIDR, &CidrOptions{
					DepthLimit: &depth, LocalityLanguage: "en", SubnetsBatchSize: &subBatch, SubnetsOffset: &subOff,
				})
				return err
			},
			bare: func(c *Client) error {
				_, err := c.NetworkEngineering.GetNetworksByCidr(ctx, ExampleCIDR, nil)
				return err
			},
			allWant: url.Values{
				"cidr": {ExampleCIDR}, "depthLimit": {"2"}, "localityLanguage": {"en"},
				"subnetsBatchSize": {"20"}, "subnetsOffset": {"3"},
			},
			bareWant: url.Values{"cidr": {ExampleCIDR}},
		},
		{
			id: "tor-exit-nodes-list", path: "/data/tor-exit-nodes-list",
			all: func(c *Client) error {
				_, err := c.NetworkEngineering.GetTorExitNodes(ctx, &TorListOptions{BatchSize: &batch25, Offset: &offset2, Sort: "ip", Order: "desc", LocalityLanguage: "en"})
				return err
			},
			bare: func(c *Client) error { _, err := c.NetworkEngineering.GetTorExitNodes(ctx, nil); return err },
			allWant: url.Values{
				"batchSize": {"25"}, "offset": {"2"}, "sort": {"ip"}, "order": {"desc"}, "localityLanguage": {"en"},
			},
			bareWant: url.Values{},
		},
		{
			id: "email-verify", path: "/data/email-verify",
			all:     func(c *Client) error { _, err := c.Verification.VerifyEmail(ctx, ExampleEmail); return err },
			allWant: url.Values{"emailAddress": {ExampleEmail}},
		},
		{
			id: "phone-number-validate", path: "/data/phone-number-validate",
			all: func(c *Client) error {
				_, err := c.Verification.ValidatePhone(ctx, ExamplePhone, ExamplePhoneCountry, lang)
				return err
			},
			bare: func(c *Client) error {
				_, err := c.Verification.ValidatePhone(ctx, ExamplePhone, ExamplePhoneCountry, nil)
				return err
			},
			allWant:  url.Values{"number": {ExamplePhone}, "countryCode": {ExamplePhoneCountry}, "localityLanguage": {"en"}},
			bareWant: url.Values{"number": {ExamplePhone}, "countryCode": {ExamplePhoneCountry}},
		},
		{
			id: "phone-number-validate-by-ip", path: "/data/phone-number-validate-by-ip",
			all: func(c *Client) error {
				_, err := c.Verification.ValidatePhoneByIp(ctx, ExamplePhone, &PhoneByIPOptions{IP: ExampleIP, LocalityLanguage: "en"})
				return err
			},
			bare:     func(c *Client) error { _, err := c.Verification.ValidatePhoneByIp(ctx, ExamplePhone, nil); return err },
			allWant:  url.Values{"number": {ExamplePhone}, "ip": {ExampleIP}, "localityLanguage": {"en"}},
			bareWant: url.Values{"number": {ExamplePhone}},
		},
		{
			id: "reverse-geocode", path: "/data/reverse-geocode",
			all: func(c *Client) error {
				_, err := c.ReverseGeocoding.ReverseGeocode(ctx, ExampleLatitude, ExampleLongitude, lang)
				return err
			},
			bare: func(c *Client) error {
				_, err := c.ReverseGeocoding.ReverseGeocode(ctx, ExampleLatitude, ExampleLongitude, nil)
				return err
			},
			allWant:  url.Values{"latitude": {"-34.93129"}, "longitude": {"138.59669"}, "localityLanguage": {"en"}},
			bareWant: url.Values{"latitude": {"-34.93129"}, "longitude": {"138.59669"}},
		},
		{
			id: "reverse-geocode-with-timezone", path: "/data/reverse-geocode-with-timezone",
			all: func(c *Client) error {
				_, err := c.ReverseGeocoding.ReverseGeocodeWithTimezone(ctx, ExampleLatitude, ExampleLongitude, lang)
				return err
			},
			bare: func(c *Client) error {
				_, err := c.ReverseGeocoding.ReverseGeocodeWithTimezone(ctx, ExampleLatitude, ExampleLongitude, nil)
				return err
			},
			allWant:  url.Values{"latitude": {"-34.93129"}, "longitude": {"138.59669"}, "localityLanguage": {"en"}},
			bareWant: url.Values{"latitude": {"-34.93129"}, "longitude": {"138.59669"}},
		},
		{
			id: "timezone-by-location", path: "/data/timezone-by-location",
			all: func(c *Client) error {
				_, err := c.ReverseGeocoding.GetTimezoneByLocation(ctx, ExampleLatitude, ExampleLongitude, utc)
				return err
			},
			bare: func(c *Client) error {
				_, err := c.ReverseGeocoding.GetTimezoneByLocation(ctx, ExampleLatitude, ExampleLongitude, nil)
				return err
			},
			allWant:  url.Values{"latitude": {"-34.93129"}, "longitude": {"138.59669"}, "utcReference": {"1700000000"}},
			bareWant: url.Values{"latitude": {"-34.93129"}, "longitude": {"138.59669"}},
		},
	}
	if len(cases) != 26 {
		t.Fatalf("expected 26 endpoints, got %d", len(cases))
	}

	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			body := readFixture(t, tc.id)
			c, rec := newClientServer(t, 200, body, 0)
			if err := tc.all(c); err != nil {
				t.Fatal(err)
			}
			hits := rec.snapshot()
			if len(hits) != 1 {
				t.Fatalf("hits %d", len(hits))
			}
			if hits[0].path != tc.path {
				t.Fatalf("path %s", hits[0].path)
			}
			assertNoKeyInURL(t, hits[0])
			assertQuery(t, hits[0].query, tc.allWant)

			dest := fixtureDest(tc.id)
			if err := decodeResponse(body, dest); err != nil {
				t.Fatal(err)
			}
			var js any
			if err := json.Unmarshal(body, &js); err != nil {
				t.Fatal(err)
			}
			matchJSON(t, tc.id, js, reflect.ValueOf(dest))
			extra, raw := rawExtra(dest)
			if string(extra["zzUnknownFutureField"]) != `"kept-by-passthrough"` {
				t.Fatalf("extra %v", extra)
			}
			if len(extra) != 1 {
				t.Fatalf("unexpected top-level extra %v", extra)
			}
			if !strings.Contains(string(raw), "zzUnknownFutureField") {
				t.Fatal("raw dropped the unknown field")
			}
			assertNestedExtras(t, reflect.ValueOf(dest))

			if tc.bare == nil {
				return
			}
			c, rec = newClientServer(t, 200, body, 0)
			if err := tc.bare(c); err != nil {
				t.Fatal(err)
			}
			hits = rec.snapshot()
			if len(hits) != 1 {
				t.Fatalf("bare hits %d", len(hits))
			}
			assertNoKeyInURL(t, hits[0])
			assertQuery(t, hits[0].query, tc.bareWant)
		})
	}
}

func fixtureDest(id string) any {
	switch id {
	case "ip-geolocation":
		return &IpGeolocationResponse{}
	case "ip-geolocation-full":
		return &IpGeolocationFullResponse{}
	case "ip-geolocation-with-confidence":
		return &IpGeolocationWithConfidenceResponse{}
	case "country-by-ip":
		return &CountryByIPResponse{}
	case "country-info":
		return &Country{}
	case "hazard-report":
		return &HazardReport{}
	case "user-risk":
		return &UserRisk{}
	case "network-by-ip":
		return &NetworkByIPResponse{}
	case "timezone-by-ip", "timezone-info", "timezone-by-location":
		return &TimeZone{}
	case "user-agent-info":
		return &UserAgentResponse{}
	case "asn-info":
		return &AsnInfoResponse{}
	case "asn-info-full":
		return &AsnInfoFullResponse{}
	case "asn-info-receiving-from":
		return &AsnReceivingFromResponse{}
	case "asn-info-transit-to":
		return &AsnTransitResponse{}
	case "asn-rank-list":
		return &AsnRankListResponse{}
	case "prefixes-list":
		return &PrefixesListResponse{}
	case "address-space-stats-ipv4":
		return &AddressSpaceStatsIpv4{}
	case "network-by-cidr":
		return &NetworkByCIDRResponse{}
	case "tor-exit-nodes-list":
		return &TorExitNodesResponse{}
	case "email-verify":
		return &EmailVerificationResponse{}
	case "phone-number-validate", "phone-number-validate-by-ip":
		return &PhoneValidationResponse{}
	case "reverse-geocode":
		return &ReverseGeocodeResponse{}
	case "reverse-geocode-with-timezone":
		return &ReverseGeocodeWithTimezoneResponse{}
	default:
		return nil
	}
}

var rawMessageType = reflect.TypeOf(json.RawMessage(nil))

func matchJSON(t *testing.T, path string, js any, v reflect.Value) {
	t.Helper()
	if !v.IsValid() {
		t.Fatalf("%s: invalid value", path)
	}
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			t.Fatalf("%s: null decoded as a Go zero, json %#v", path, js)
		}
		v = v.Elem()
	}
	switch j := js.(type) {
	case map[string]any:
		if v.Kind() != reflect.Struct {
			t.Fatalf("%s: want struct, got %s", path, v.Kind())
		}
		tags := fieldsByJSON(v.Type())
		for key, child := range j {
			if key == "zzUnknownFutureField" {
				continue
			}
			sf, ok := tags[key]
			if !ok {
				t.Errorf("%s: json key %q is not modelled", path, key)
				continue
			}
			matchJSON(t, path+"."+key, child, v.FieldByIndex(sf.Index))
		}
	case []any:
		if v.Type() == rawMessageType {
			return
		}
		if v.Kind() != reflect.Slice {
			t.Fatalf("%s: want slice, got %s", path, v.Type())
		}
		if len(j) == 0 || v.Len() == 0 {
			t.Fatalf("%s: empty array", path)
		}
		matchJSON(t, path+"[0]", j[0], v.Index(0))
	case bool:
		if v.Kind() != reflect.Bool || v.Bool() != j {
			t.Fatalf("%s: bool %#v into %s", path, j, v.Kind())
		}
	case float64:
		if v.Type() == reflect.TypeOf(BigCount{}) {
			if j != float64(int64(j)) {
				t.Fatalf("%s: json number %v is not an exact integer in the generic decoder", path, j)
			}
			want := new(big.Int).SetInt64(int64(j))
			got := big.Int(v.Interface().(BigCount))
			if got.Cmp(want) != 0 {
				t.Fatalf("%s: %s != %s", path, got.String(), want.String())
			}
			return
		}
		switch v.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if v.Int() != int64(j) {
				t.Fatalf("%s: %v != %v", path, v.Int(), j)
			}
		case reflect.Float32, reflect.Float64:
			if v.Float() != j {
				t.Fatalf("%s: %v != %v", path, v.Float(), j)
			}
		default:
			t.Fatalf("%s: number into %s", path, v.Kind())
		}
	case string:
		if v.Kind() != reflect.String || v.String() != j {
			t.Fatalf("%s: string %q into %s %v", path, j, v.Kind(), v)
		}
	default:
		t.Fatalf("%s: unsupported json %T", path, js)
	}
}

func fieldsByJSON(t reflect.Type) map[string]reflect.StructField {
	out := map[string]reflect.StructField{}
	var rec func(reflect.Type, []int)
	rec = func(typ reflect.Type, prefix []int) {
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			idx := append(append([]int{}, prefix...), i)
			name := strings.Split(f.Tag.Get("json"), ",")[0]
			if f.Anonymous && (name == "" || f.Tag.Get("json") == "") {
				ft := f.Type
				if ft.Kind() == reflect.Ptr {
					ft = ft.Elem()
				}
				if ft.Kind() == reflect.Struct {
					rec(ft, idx)
					continue
				}
			}
			if name == "" || name == "-" {
				continue
			}
			f.Index = idx
			out[name] = f
		}
	}
	rec(t, nil)
	return out
}

func rawExtra(dest any) (map[string]json.RawMessage, json.RawMessage) {
	v := reflect.ValueOf(dest)
	extra := v.MethodByName("Extra").Call(nil)[0].Interface().(map[string]json.RawMessage)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	return extra, v.FieldByName("Raw").Interface().(json.RawMessage)
}

func assertNestedExtras(t *testing.T, v reflect.Value) {
	t.Helper()
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			name := v.Type().Field(i).Name
			if name == "Raw" || name == "Extra" {
				continue
			}
			// The root object's Extra is checked by the caller. Children are not.
			assertNestedExtrasFromChildren(t, v.Field(i))
		}
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			assertNestedExtrasFromChildren(t, v.Index(i))
		}
	}
}

func assertNestedExtrasFromChildren(t *testing.T, v reflect.Value) {
	t.Helper()
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Struct:
		if extra := v.FieldByName("Extra"); extra.IsValid() && extra.Len() > 0 {
			t.Fatalf("%s unexpected nested extra %v", v.Type(), extra.Interface())
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).Name == "Raw" || v.Type().Field(i).Name == "Extra" {
				continue
			}
			assertNestedExtrasFromChildren(t, v.Field(i))
		}
	case reflect.Slice:
		if v.Type() == rawMessageType {
			return
		}
		for i := 0; i < v.Len(); i++ {
			assertNestedExtrasFromChildren(t, v.Index(i))
		}
	}
}
