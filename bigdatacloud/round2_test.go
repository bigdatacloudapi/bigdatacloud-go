package bigdatacloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRedirectIsNotFollowed(t *testing.T) {
	for _, supplied := range []bool{false, true} {
		t.Run(fmt.Sprintf("supplied=%v", supplied), func(t *testing.T) {
			var aHits, bHits int
			var bKey string
			b := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				bHits++
				bKey = r.Header.Get(apiKeyHeader)
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"ip":"no"}`))
			}))
			ln, err := net.Listen("tcp", "localhost:0")
			if err != nil {
				t.Fatal(err)
			}
			b.Listener = ln
			b.Start()
			t.Cleanup(b.Close)

			a := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				aHits++
				if r.Header.Get(apiKeyHeader) == "" {
					t.Errorf("server A did not receive the key")
				}
				http.Redirect(w, r, b.URL+"/data/ip-geolocation", http.StatusFound)
			}))
			t.Cleanup(a.Close)

			var c *Client
			if supplied {
				caller := &http.Client{Timeout: 5 * time.Second}
				c, err = NewClient("SECRETKEY123", WithBaseURL(a.URL), WithHTTPClient(caller), WithMaxRetries(2))
				if caller.CheckRedirect != nil {
					t.Fatal("caller client was modified")
				}
			} else {
				c, err = NewClient("SECRETKEY123", WithBaseURL(a.URL), WithMaxRetries(2))
			}
			if err != nil {
				t.Fatal(err)
			}
			c.retryBase = time.Millisecond
			got, err := c.IpGeolocation.Get(context.Background(), ExampleIP, nil)
			if got != nil {
				t.Fatal("expected a nil result")
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.Kind != KindServer || apiErr.Description != "unexpected redirect" {
				t.Fatalf("%v", err)
			}
			if strings.Contains(err.Error(), "SECRETKEY123") {
				t.Fatal("key in error")
			}
			if aHits != 1 {
				t.Fatalf("redirect was retried: %d", aHits)
			}
			if bHits != 0 || bKey != "" {
				t.Fatalf("server B received %d requests, key %q", bHits, bKey)
			}
		})
	}
}

func TestRetriesAndDefaultAttempts(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		retries int
		useDef  bool
		want    int
		kind    ErrorKind
	}{
		{"default 500", 500, 0, true, 3, KindServer},
		{"501", 501, 2, false, 3, KindServer},
		{"520", 520, 2, false, 3, KindServer},
		{"429", 429, 2, false, 1, KindInvalidRequest},
		{"302", 302, 2, false, 1, KindServer},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var n int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n++
				w.WriteHeader(tc.status)
				_, _ = ioWrite(w, `{"description":"status"}`)
			}))
			t.Cleanup(srv.Close)
			opts := []Option{WithBaseURL(srv.URL)}
			if !tc.useDef {
				opts = append(opts, WithMaxRetries(tc.retries))
			}
			c, err := NewClient("test-key", opts...)
			if err != nil {
				t.Fatal(err)
			}
			c.retryBase = time.Millisecond
			got, err := c.IpGeolocation.GetHazardReport(context.Background(), ExampleIP)
			if got != nil {
				t.Fatal("nil result expected")
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.Kind != tc.kind {
				t.Fatalf("kind %v err %v", tc.kind, err)
			}
			if n != tc.want {
				t.Fatalf("attempts %d, want %d", n, tc.want)
			}
		})
	}
}

func ioWrite(w http.ResponseWriter, s string) (int, error) { return w.Write([]byte(s)) }

func TestKeyHygiene(t *testing.T) {
	const secret = "Zz9uniqueKey"
	if _, err := NewClient("bad key"); !errors.Is(err, ErrConfiguration) || strings.Contains(err.Error(), "bad key") {
		t.Fatalf("space: %v", err)
	}
	if _, err := NewClient("bad\tkey"); !errors.Is(err, ErrConfiguration) || strings.Contains(err.Error(), "bad") {
		t.Fatalf("tab: %v", err)
	}
	var sent string
	trimSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent = r.Header.Get(apiKeyHeader)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ip":"ok"}`))
	}))
	t.Cleanup(trimSrv.Close)
	trimmed, err := NewClient("  "+secret+"  ", WithBaseURL(trimSrv.URL), WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := trimmed.IpGeolocation.Get(context.Background(), ExampleIP, nil); err != nil {
		t.Fatal(err)
	}
	if sent != secret {
		t.Fatalf("key was not trimmed: %q", sent)
	}

	c, err := NewClient(secret)
	if err != nil {
		t.Fatal(err)
	}
	printed := fmt.Sprintf("%v %+v %#v %s %v %+v %#v", c, c, c, c, *c, *c, *c)
	if strings.Contains(printed, secret) {
		t.Fatalf("key in fmt output %s", printed)
	}
	encoded, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), secret) {
		t.Fatalf("key in json %s", encoded)
	}
	if c.http.Transport == nil || c.http.Transport == http.DefaultTransport {
		t.Fatal("owned client uses the process-wide transport")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `{"description":"rejected %s"}`, secret)
	}))
	t.Cleanup(srv.Close)
	c, err = NewClient(secret, WithBaseURL(srv.URL), WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.IpGeolocation.Get(context.Background(), ExampleIP, nil)
	if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), secret[:4]) {
		t.Fatalf("key leaked: %v", err)
	}
	if !strings.Contains(err.Error(), "[redacted]") {
		t.Fatalf("missing redaction: %v", err)
	}
}

func TestBaseURLValidation(t *testing.T) {
	for _, raw := range []string{"api-bdc.net", "ftp://example.com/data", "http://example.com"} {
		if _, err := NewClient("test-key", WithBaseURL(raw)); !errors.Is(err, ErrConfiguration) {
			t.Fatalf("%s: %v", raw, err)
		}
	}
	if _, err := NewClient("test-key", WithBaseURL("http://127.0.0.1:9")); err != nil {
		t.Fatal(err)
	}
	if _, err := NewClient("test-key", WithBaseURL("http://localhost:9")); err != nil {
		t.Fatal(err)
	}
	if _, err := NewClient("test-key", WithBaseURL("http://[::1]:9")); err != nil {
		t.Fatal(err)
	}
}

func TestNaNCoordinatesAndDepthLimit(t *testing.T) {
	c, rec := newClientServer(t, 200, []byte(`{}`), 0)
	ctx := context.Background()
	if _, err := c.ReverseGeocoding.ReverseGeocode(ctx, math.NaN(), math.NaN(), nil); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	zero := int64(0)
	neg := int64(-1)
	if _, err := c.NetworkEngineering.GetNetworksByCidr(ctx, ExampleCIDR, &CidrOptions{DepthLimit: &zero}); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	if _, err := c.NetworkEngineering.GetNetworksByCidr(ctx, ExampleCIDR, &CidrOptions{DepthLimit: &neg}); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	if len(rec.snapshot()) != 0 {
		t.Fatalf("validation issued a request: %d", len(rec.snapshot()))
	}
}

func TestUndecodableSuccessBodies(t *testing.T) {
	for _, body := range []string{"", "null", "  null  ", "{not json"} {
		c, rec := newClientServer(t, 200, []byte(body), 2)
		got, err := c.IpGeolocation.Get(context.Background(), ExampleIP, nil)
		if got != nil {
			t.Fatalf("body %q returned a value", body)
		}
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Kind != KindServer || apiErr.Endpoint != "/data/ip-geolocation" {
			t.Fatalf("body %q: %v", body, err)
		}
		if len(rec.snapshot()) != 1 {
			t.Fatalf("body %q retried: %d", body, len(rec.snapshot()))
		}
	}
}

func TestTimeoutCoversBodyRead(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		time.Sleep(2 * time.Second)
		_, _ = w.Write([]byte(`{"ip":"late"}`))
	}))
	t.Cleanup(srv.Close)
	for _, supplied := range []bool{false, true} {
		t.Run(fmt.Sprintf("supplied=%v", supplied), func(t *testing.T) {
			var opts []Option
			opts = append(opts, WithBaseURL(srv.URL), WithMaxRetries(0))
			if supplied {
				opts = append(opts, WithHTTPClient(&http.Client{Timeout: 200 * time.Millisecond}))
			} else {
				opts = append(opts, WithTimeout(200*time.Millisecond))
			}
			c, err := NewClient("test-key", opts...)
			if err != nil {
				t.Fatal(err)
			}
			start := time.Now()
			got, err := c.IpGeolocation.Get(context.Background(), ExampleIP, nil)
			if got != nil || !errors.Is(err, ErrNetwork) {
				t.Fatalf("got %v err %v", got, err)
			}
			if time.Since(start) > time.Second {
				t.Fatalf("body read was not bounded: %s", time.Since(start))
			}
		})
	}
}

func TestExtraIgnoresCaseAndNilCount(t *testing.T) {
	var risk UserRisk
	if err := decodeResponse([]byte(`{"Risk":"low","zzUnknownFutureField":"kept"}`), &risk); err != nil {
		t.Fatal(err)
	}
	if risk.Risk == nil || *risk.Risk != "low" {
		t.Fatalf("risk %v", risk.Risk)
	}
	if _, ok := risk.Extra()["Risk"]; ok {
		t.Fatal("matched key was also stored as extra")
	}
	if string(risk.Extra()["zzUnknownFutureField"]) != `"kept"` {
		t.Fatalf("extra %v", risk.Extra())
	}
	var n *BigCount
	if n.String() != "" || n.IsUint64() {
		t.Fatal("nil count")
	}
	if v, ok := n.Uint64(); v != 0 || ok {
		t.Fatal("nil uint64")
	}
}
