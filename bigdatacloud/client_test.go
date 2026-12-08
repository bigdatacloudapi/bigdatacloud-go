package bigdatacloud

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

type hit struct {
	method   string
	path     string
	rawQuery string
	header   http.Header
	query    url.Values
	url      string
}

type recorder struct {
	mu   sync.Mutex
	hits []hit
}

func (r *recorder) snapshot() []hit {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]hit, len(r.hits))
	copy(out, r.hits)
	return out
}

func newClientServer(t *testing.T, status int, body []byte, retries int) (*Client, *recorder) {
	t.Helper()
	rec := &recorder{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.mu.Lock()
		rec.hits = append(rec.hits, hit{
			method:   r.Method,
			path:     r.URL.Path,
			rawQuery: r.URL.RawQuery,
			header:   r.Header.Clone(),
			query:    r.URL.Query(),
			url:      r.URL.String(),
		})
		rec.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	c, err := NewClient("test-key", WithBaseURL(srv.URL), WithMaxRetries(retries))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	c.retryBase = time.Millisecond
	return c, rec
}

func assertNoKeyInURL(t *testing.T, h hit) {
	t.Helper()
	if h.header.Get("x-bdc-key") != "test-key" {
		t.Fatalf("x-bdc-key = %q", h.header.Get("x-bdc-key"))
	}
	if h.query.Get("key") != "" || strings.Contains(h.rawQuery, "key=") || strings.Contains(h.url, "test-key") {
		t.Fatalf("api key leaked into the URL %s", h.url)
	}
	if h.method != http.MethodGet {
		t.Fatalf("method %s", h.method)
	}
	if h.header.Get("Accept") != "application/json" {
		t.Fatalf("Accept %q", h.header.Get("Accept"))
	}
	if !strings.HasPrefix(h.header.Get("User-Agent"), "bigdatacloud-go/"+Version) {
		t.Fatalf("User-Agent %q", h.header.Get("User-Agent"))
	}
}

func assertQuery(t *testing.T, got url.Values, want url.Values) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("query %v, want %v", got, want)
	}
	for k, vs := range want {
		if got.Get(k) != vs[0] {
			t.Fatalf("param %s = %q, want %q (query %v)", k, got.Get(k), vs[0], got)
		}
	}
}

func TestNewClient_EmptyKey(t *testing.T) {
	if _, err := NewClient(""); !errors.Is(err, ErrConfiguration) {
		t.Fatalf("empty key: %v", err)
	}
	if _, err := NewClient("   "); !errors.Is(err, ErrConfiguration) {
		t.Fatalf("whitespace key: %v", err)
	}
	var apiErr *APIError
	if _, err := NewClient(""); !errors.As(err, &apiErr) || apiErr.Kind != KindConfiguration {
		t.Fatalf("expected configuration APIError, got %v", err)
	}
}

func TestNewClientFromEnvironment_Missing(t *testing.T) {
	t.Setenv("BIGDATACLOUD_API_KEY", "")
	if _, err := NewClientFromEnvironment(); !errors.Is(err, ErrConfiguration) {
		t.Fatalf("missing env: %v", err)
	}
}

func TestNewClient_GroupsAndUserAgent(t *testing.T) {
	c, err := NewClient("test-key")
	if err != nil {
		t.Fatal(err)
	}
	if c.IpGeolocation == nil || c.NetworkEngineering == nil || c.Verification == nil || c.ReverseGeocoding == nil {
		t.Fatal("groups must be set")
	}
	if !strings.Contains(userAgent, Version) {
		t.Fatalf("user agent %q", userAgent)
	}
}

func TestErrors_MappingAndNoKeyLeak(t *testing.T) {
	const secret = "abcdSECRETVALUE"
	cases := []struct {
		name     string
		status   int
		body     string
		kind     ErrorKind
		sentinel error
	}{
		{"invalid key wording alone", 403, `{"status":403,"description":"invalid api key"}`, KindAccessDenied, ErrAccessDenied},
		{"quota word alone", 403, `{"status":403,"description":"monthly quota exceeded"}`, KindAccessDenied, ErrAccessDenied},
		{"generic access or quota sentence", 403, `{"status":403,"description":"access denied or your quota limit has been exceeded"}`, KindInvalidKey, ErrInvalidKey},
		{"monthly quota reached", 403, `{"status":403,"description":"the maximum allowed amount of monthly api requests has been reached"}`, KindQuotaExceeded, ErrQuotaExceeded},
		{"access denied", 403, `{"status":403,"description":"forbidden"}`, KindAccessDenied, ErrAccessDenied},
		{"not found", 404, `{"status":404,"description":"no valid entry"}`, KindNotFound, ErrNotFound},
		{"bad request", 400, `{"status":400,"description":"bad request"}`, KindInvalidRequest, ErrInvalidRequest},
		{"bad ip", 405, `{"status":405,"description":"The requested IP address is not valid"}`, KindInvalidRequest, ErrInvalidRequest},
		{"not acceptable", 406, `{"status":406,"description":"sort is not acceptable"}`, KindInvalidRequest, ErrInvalidRequest},
		{"http 401", 401, `{"status":401,"description":"unauthorised"}`, KindInvalidRequest, ErrInvalidRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.ReplaceAll(tc.body, "invalid api key", "invalid api key "+secret)
			c, rec := newClientServer(t, tc.status, []byte(body), 0)
			c.apiKey = secret
			_, err := c.IpGeolocation.Get(context.Background(), ExampleIP, nil)
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("got %T %v", err, err)
			}
			if apiErr.Kind != tc.kind || !errors.Is(err, tc.sentinel) {
				t.Fatalf("kind %s err %v", apiErr.Kind, err)
			}
			if apiErr.StatusCode != tc.status {
				t.Fatalf("status %d", apiErr.StatusCode)
			}
			if strings.Contains(err.Error(), secret) || strings.Contains(apiErr.Body, secret) || strings.Contains(apiErr.Description, secret) {
				t.Fatalf("key leaked: %s body %s", err.Error(), apiErr.Body)
			}
			if len(rec.snapshot()) != 1 {
				t.Fatalf("retried a non-retryable status: %d hits", len(rec.snapshot()))
			}
		})
	}
}

func TestRetry_ServerThenSuccess(t *testing.T) {
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if n < 3 {
			w.WriteHeader(500)
			_, _ = io.WriteString(w, `{"status":500,"description":"try again"}`)
			return
		}
		w.WriteHeader(200)
		_, _ = io.WriteString(w, `{"ip":"ok"}`)
	}))
	defer srv.Close()
	c, err := NewClient("test-key", WithBaseURL(srv.URL), WithMaxRetries(2))
	if err != nil {
		t.Fatal(err)
	}
	c.retryBase = time.Millisecond
	got, err := c.IpGeolocation.Get(context.Background(), ExampleIP, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.IP == nil || *got.IP != "ok" || n != 3 {
		t.Fatalf("ip %v attempts %d", got.IP, n)
	}
}

func TestRetry_GivesUpAndDoesNotRetryNotFound(t *testing.T) {
	c, rec := newClientServer(t, 500, []byte(`{"description":"down"}`), 2)
	_, err := c.IpGeolocation.GetHazardReport(context.Background(), ExampleIP)
	if !errors.Is(err, ErrServer) {
		t.Fatal(err)
	}
	if len(rec.snapshot()) != 3 {
		t.Fatalf("attempts %d", len(rec.snapshot()))
	}

	c, rec = newClientServer(t, 404, []byte(`{"description":"missing"}`), 2)
	_, err = c.IpGeolocation.GetHazardReport(context.Background(), ExampleIP)
	if !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if len(rec.snapshot()) != 1 {
		t.Fatalf("404 was retried: %d", len(rec.snapshot()))
	}
}

func TestNetworkError_Retries(t *testing.T) {
	var n int
	c, err := NewClient("test-key", WithMaxRetries(2), WithHTTPClient(&http.Client{
		Transport: roundTripper(func(*http.Request) (*http.Response, error) {
			n++
			return nil, errors.New(`Get "https://api-bdc.net/data/user-risk?ip=` + ExampleIP + `&localityLanguage=en": dial tcp: connection refused`)
		}),
	}))
	if err != nil {
		t.Fatal(err)
	}
	c.retryBase = time.Millisecond
	_, err = c.IpGeolocation.GetUserRisk(context.Background(), ExampleIP)
	if !errors.Is(err, ErrNetwork) {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("attempts %d", n)
	}
	if strings.Contains(err.Error(), "test-key") {
		t.Fatal("key in network error")
	}
	if strings.Contains(err.Error(), "?") || strings.Contains(err.Error(), ExampleIP) {
		t.Fatalf("query string leaked into network error: %s", err.Error())
	}
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestClientValidation_NoRequest(t *testing.T) {
	c, rec := newClientServer(t, 200, []byte(`{}`), 0)
	ctx := context.Background()
	if _, err := c.IpGeolocation.GetAsnInfo(ctx, "  ", nil); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	if _, err := c.IpGeolocation.ParseUserAgent(ctx, ""); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	if _, err := c.Verification.ValidatePhone(ctx, "", "us", nil); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	if _, err := c.Verification.VerifyEmail(ctx, ""); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	if _, err := c.ReverseGeocoding.ReverseGeocode(ctx, 91, 0, nil); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	if _, err := c.ReverseGeocoding.ReverseGeocode(ctx, 0, 181, nil); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	tooBig := int64(51)
	if _, err := c.NetworkEngineering.GetReceivingFrom(ctx, ExampleASN, &PeerPageOptions{BatchSize: &tooBig}); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	peers := int64(51)
	if _, err := c.NetworkEngineering.GetAsnInfoFull(ctx, ExampleASN, &AsnFullOptions{PeersCap: &peers}); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	if len(rec.snapshot()) != 0 {
		t.Fatalf("validation issued a request: %d", len(rec.snapshot()))
	}
}

func TestRequest_DataPathOnly(t *testing.T) {
	c, rec := newClientServer(t, 200, []byte(`{"ok":true}`), 0)
	body, err := c.Request(context.Background(), "hazard-report", map[string]string{"ip": ExampleIP})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "ok") {
		t.Fatalf("body %s", body)
	}
	hits := rec.snapshot()
	if len(hits) != 1 || hits[0].path != "/data/hazard-report" || hits[0].query.Get("ip") != ExampleIP {
		t.Fatalf("hit %+v", hits)
	}
	assertNoKeyInURL(t, hits[0])

	for _, p := range []string{"/graphql/ip-geolocation", "https://api-bdc.net/data/ip-geolocation", "/data/../secret", "", "/data"} {
		if _, err := c.Request(context.Background(), p, nil); !errors.Is(err, ErrConfiguration) {
			t.Fatalf("path %q: %v", p, err)
		}
	}
	if _, err := c.Request(context.Background(), "ip-geolocation", map[string]string{"key": "nope"}); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	if len(rec.snapshot()) != 1 {
		t.Fatalf("rejected paths still requested: %d", len(rec.snapshot()))
	}
}

func TestNullsStayNullAndUnknownNestedField(t *testing.T) {
	var hazard HazardReport
	raw := []byte(`{"isAnycast":null,"isKnownAsVpn":false,"hostingLikelihood":null,"zzUnknownFutureField":"kept"}`)
	if err := json.Unmarshal(raw, &hazard); err != nil {
		t.Fatal(err)
	}
	if hazard.IsAnycast != nil || hazard.HostingLikelihood != nil {
		t.Fatalf("null became a value: anycast %v likelihood %v", hazard.IsAnycast, hazard.HostingLikelihood)
	}
	if hazard.IsKnownAsVpn == nil || *hazard.IsKnownAsVpn {
		t.Fatalf("false boolean = %v", hazard.IsKnownAsVpn)
	}
	if string(hazard.Extra["zzUnknownFutureField"]) != `"kept"` {
		t.Fatalf("extra %s", hazard.Extra["zzUnknownFutureField"])
	}
	if !strings.Contains(string(hazard.Raw), "zzUnknownFutureField") {
		t.Fatal("raw dropped the unknown field")
	}

	var country CountryByIPResponse
	if err := json.Unmarshal([]byte(`{"country":{"name":"Australia","zzNested":1},"zzUnknownFutureField":"top"}`), &country); err != nil {
		t.Fatal(err)
	}
	if string(country.Extra["zzUnknownFutureField"]) != `"top"` {
		t.Fatal("top extra missing")
	}
	if string(country.Country.Extra["zzNested"]) != `1` {
		t.Fatalf("nested extra %s", country.Country.Extra["zzNested"])
	}
	if country.Country.Name == nil || *country.Country.Name != "Australia" {
		t.Fatalf("name %v", country.Country.Name)
	}

	var partial Country
	if err := json.Unmarshal([]byte(`{"name":null,"isoAlpha2":"AU"}`), &partial); err != nil {
		t.Fatal(err)
	}
	if partial.Name != nil {
		t.Fatalf("null string became %q", *partial.Name)
	}
	if partial.IsoAlpha2 == nil || *partial.IsoAlpha2 != "AU" {
		t.Fatalf("iso %v", partial.IsoAlpha2)
	}
}

func TestDecodeErrorNamesEndpoint(t *testing.T) {
	c, _ := newClientServer(t, 200, []byte(`{ not json`), 0)
	_, err := c.IpGeolocation.Get(context.Background(), ExampleIP, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Kind != KindServer || !errors.Is(err, ErrServer) {
		t.Fatalf("decode error must be a server *APIError, got %T %v", err, err)
	}
	if !strings.Contains(err.Error(), "ip-geolocation") {
		t.Fatal(err)
	}
	var syntax *json.SyntaxError
	if !errors.As(err, &syntax) {
		t.Fatalf("cause not unwrapped: %v", err)
	}
}

func gp(lat, lng float64) GeoPoint {
	return GeoPoint{Latitude: &lat, Longitude: &lng}
}

func TestSplitIntoPolygons(t *testing.T) {
	if len(SplitIntoPolygons(nil)) != 0 || len(SplitIntoPolygons([]GeoPoint{})) != 0 {
		t.Fatal("empty input")
	}
	var pts []GeoPoint
	for poly := 0; poly < 3; poly++ {
		base := float64(poly * 10)
		pts = append(pts, gp(base, 0), gp(base, 1), gp(base+1, 1), gp(base, 0))
	}
	rings := SplitIntoPolygons(pts)
	if len(rings) != 3 {
		t.Fatalf("rings %d", len(rings))
	}
	if !IsMultiPolygon(pts) {
		t.Fatal("expected multiple polygons")
	}
	trailing := []GeoPoint{gp(0, 0), gp(0, 1), gp(1, 1), gp(0, 0), gp(5, 5), gp(5, 6), gp(6, 6)}
	if len(SplitIntoPolygons(trailing)) != 2 {
		t.Fatal("trailing ring dropped")
	}
}
