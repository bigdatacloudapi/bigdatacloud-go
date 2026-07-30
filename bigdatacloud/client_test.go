// Test suite for the BigDataCloud Go SDK.
//
// Mirrors the canonical suite in bigdatacloud-dotnet:
//   - construction / validation
//   - REST parsing
//   - REST error handling (status, body, Description)
//   - confidence-area multi-polygon splitting
//   - transport headers (User-Agent)
//   - API key never leaked into errors
//
// Run:  go test ./...
// Live tests run only when BIGDATACLOUD_API_KEY is set.
package bigdatacloud

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// ── Helpers ──────────────────────────────────────────────────────────────────

// stubServer returns a client pointed at a test server serving the given response.
func stubServer(t *testing.T, status int, body string) (*Client, *http.Request) {
	t.Helper()
	var captured *http.Request

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = r.Clone(r.Context())
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient("test-key")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	c.baseURL = srv.URL + "/"

	return c, captured
}

// doGet performs a request and returns the captured server-side request.
func doGet(t *testing.T, status int, body string) (error, *http.Request) {
	t.Helper()
	var captured *http.Request

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = r.Clone(r.Context())
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	c, err := NewClient("test-key")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	c.baseURL = srv.URL + "/"

	_, err = c.IPGeolocation.Get(context.Background(), "1.1.1.1", "en")
	return err, captured
}

func pt(lat, lng float64) GeoPoint {
	return GeoPoint{Latitude: lat, Longitude: lng}
}

// ── Construction ─────────────────────────────────────────────────────────────

func TestNewClient_EmptyKey_Errors(t *testing.T) {
	if _, err := NewClient(""); err == nil {
		t.Fatal("expected an error for an empty API key")
	}
	if _, err := NewClient("   "); err == nil {
		t.Fatal("expected an error for a whitespace API key")
	}
}

func TestNewClient_ValidKey_ExposesAllGroups(t *testing.T) {
	c, err := NewClient("test-key")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if c.IPGeolocation == nil || c.ReverseGeocoding == nil ||
		c.Verification == nil || c.NetworkEngineering == nil {
		t.Fatal("all four API groups must be initialised")
	}
}

// ── Transport ────────────────────────────────────────────────────────────────

func TestUserAgent_IsSentAndIdentifiesSDK(t *testing.T) {
	err, req := doGet(t, 200, `{"ip":"1.1.1.1"}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ua := req.Header.Get("User-Agent")
	if !strings.HasPrefix(ua, "bigdatacloud-go/") {
		t.Fatalf("User-Agent must identify the SDK, got %q", ua)
	}
	if !strings.Contains(ua, Version) {
		t.Fatalf("User-Agent must contain the version %q, got %q", Version, ua)
	}
}

func TestAPIKey_IsSentAsQueryParam(t *testing.T) {
	err, req := doGet(t, 200, `{"ip":"1.1.1.1"}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := req.URL.Query().Get("key"); got != "test-key" {
		t.Fatalf("expected the API key as a query param, got %q", got)
	}
}

// ── Error handling ───────────────────────────────────────────────────────────

func TestAPIError_ExposesDescriptionAndBody(t *testing.T) {
	body := `{"status":403,"description":"access denied or your quota limit has been exceeded"}`
	err, _ := doGet(t, 403, body)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 403 {
		t.Fatalf("expected status 403, got %d", apiErr.StatusCode)
	}
	if apiErr.Body == "" {
		t.Fatal("Body must not be empty")
	}
	want := "access denied or your quota limit has been exceeded"
	if apiErr.Description != want {
		t.Fatalf("expected description %q, got %q", want, apiErr.Description)
	}
	if !strings.Contains(apiErr.Error(), "quota limit") {
		t.Fatalf("Error() should include the description, got %q", apiErr.Error())
	}
}

func TestAPIError_NonJSONBody_StillReportsCleanly(t *testing.T) {
	err, _ := doGet(t, 500, `<html>500</html>`)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 500 {
		t.Fatalf("expected status 500, got %d", apiErr.StatusCode)
	}
	if apiErr.Description != "" {
		t.Fatalf("expected an empty description for a non-JSON body, got %q", apiErr.Description)
	}
}

func TestMalformedSuccessPayload_ReturnsWrappedError(t *testing.T) {
	err, _ := doGet(t, 200, `{ not valid json`)
	if err == nil {
		t.Fatal("expected an error for a malformed payload")
	}
	if !strings.Contains(err.Error(), "ip-geolocation") {
		t.Fatalf("error should name the endpoint, got %q", err.Error())
	}
}

func TestAPIKey_NeverAppearsInError(t *testing.T) {
	const secret = "super-secret-key-value"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		_, _ = w.Write([]byte(`{"status":403,"description":"denied"}`))
	}))
	defer srv.Close()

	c, err := NewClient(secret)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	c.baseURL = srv.URL + "/"

	_, err = c.IPGeolocation.Get(context.Background(), "1.1.1.1", "en")
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatal("the API key must never appear in an error message")
	}
}

// ── Confidence area ──────────────────────────────────────────────────────────

func TestSplitIntoPolygons_EmptyInput(t *testing.T) {
	if got := SplitIntoPolygons(nil); len(got) != 0 {
		t.Fatalf("expected no rings for nil input, got %d", len(got))
	}
	if got := SplitIntoPolygons([]GeoPoint{}); len(got) != 0 {
		t.Fatalf("expected no rings for empty input, got %d", len(got))
	}
}

func TestSplitIntoPolygons_MultiPolygon(t *testing.T) {
	var pts []GeoPoint
	for poly := 0; poly < 3; poly++ {
		base := float64(poly * 10)
		pts = append(pts, pt(base, 0), pt(base, 1), pt(base+1, 1), pt(base, 0))
	}

	rings := SplitIntoPolygons(pts)
	if len(rings) != 3 {
		t.Fatalf("expected 3 rings, got %d", len(rings))
	}
	for i, r := range rings {
		if len(r) != 4 {
			t.Fatalf("ring %d: expected 4 points, got %d", i, len(r))
		}
	}
}

func TestSplitIntoPolygons_TrailingUnclosedRingNotDropped(t *testing.T) {
	pts := []GeoPoint{
		pt(0, 0), pt(0, 1), pt(1, 1), pt(0, 0), // closed
		pt(5, 5), pt(5, 6), pt(6, 6), // unclosed
	}

	rings := SplitIntoPolygons(pts)
	if len(rings) != 2 {
		t.Fatalf("trailing unclosed ring must not be dropped: expected 2 rings, got %d", len(rings))
	}
}

// ── Live integration ─────────────────────────────────────────────────────────

func liveKey(t *testing.T) string {
	t.Helper()
	key := os.Getenv("BIGDATACLOUD_API_KEY")
	if key == "" {
		t.Skip("Set BIGDATACLOUD_API_KEY to run live integration tests.")
	}
	return key
}

func TestLive_IPGeolocation(t *testing.T) {
	c, err := NewClient(liveKey(t))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer c.Close()

	geo, err := c.IPGeolocation.GetFull(context.Background(), "1.1.1.1", "en")
	if err != nil {
		t.Fatalf("live call failed: %v", err)
	}
	if geo.IP != "1.1.1.1" {
		t.Fatalf("expected ip 1.1.1.1, got %q", geo.IP)
	}

	rings := SplitIntoPolygons(geo.ConfidenceArea)
	if len(rings) < 1 {
		t.Fatal("expected at least one confidence-area ring")
	}
	for i, ring := range rings {
		first, last := ring[0], ring[len(ring)-1]
		if first.Latitude != last.Latitude || first.Longitude != last.Longitude {
			t.Fatalf("ring %d is not closed", i)
		}
	}
}

func TestLive_InvalidKey_SurfacesDescription(t *testing.T) {
	liveKey(t) // ensures live tests are enabled

	c, err := NewClient("INVALID")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer c.Close()

	_, err = c.IPGeolocation.Get(context.Background(), "1.1.1.1", "en")

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 403 {
		t.Fatalf("expected status 403, got %d", apiErr.StatusCode)
	}
	if apiErr.Description == "" {
		t.Fatal("expected the API to supply an error description")
	}
}
