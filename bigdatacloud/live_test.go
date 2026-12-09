package bigdatacloud

import (
	"context"
	"errors"
	"os"
	"testing"
)

func liveClient(t *testing.T) *Client {
	t.Helper()
	if os.Getenv("BIGDATACLOUD_API_KEY") == "" || os.Getenv("BIGDATACLOUD_LIVE") != "1" {
		t.Skip("Set BIGDATACLOUD_API_KEY and BIGDATACLOUD_LIVE=1 to run live integration tests.")
	}
	c, err := NewClientFromEnvironment()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestLive_IPGeolocation(t *testing.T) {
	c := liveClient(t)
	geo, err := c.IpGeolocation.Get(context.Background(), ExampleIP, nil)
	if err != nil {
		t.Fatal(err)
	}
	if geo.IP == nil || *geo.IP == "" || geo.Country.Name == nil || *geo.Country.Name == "" {
		t.Fatalf("unexpected geolocation payload ip=%v country=%v", geo.IP, geo.Country.Name)
	}
}

func TestLive_HazardReportLogsAnycast(t *testing.T) {
	c := liveClient(t)
	ctx := context.Background()
	report, err := c.IpGeolocation.GetHazardReport(ctx, ExampleIP)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("hazardReport.isAnycast=%v", report.IsAnycast)
	full, err := c.IpGeolocation.GetFull(ctx, ExampleIP, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("ip-geolocation-full hazardReport.isAnycast=%v", full.HazardReport.IsAnycast)
}

func TestLive_ReverseGeocode(t *testing.T) {
	c := liveClient(t)
	place, err := c.ReverseGeocoding.ReverseGeocode(context.Background(), ExampleLatitude, ExampleLongitude, nil)
	if err != nil {
		t.Fatal(err)
	}
	if (place.CountryCode == nil || *place.CountryCode == "") && (place.City == nil || *place.City == "") {
		t.Fatal("reverse geocode returned an empty place")
	}
}

func TestLive_AsnInfo(t *testing.T) {
	c := liveClient(t)
	asn, err := c.IpGeolocation.GetAsnInfo(context.Background(), ExampleASN, nil)
	if err != nil {
		t.Fatal(err)
	}
	if asn.ASN == nil || *asn.ASN == "" {
		t.Fatal("empty asn")
	}
}

func TestLive_CountryInfo(t *testing.T) {
	c := liveClient(t)
	country, err := c.IpGeolocation.GetCountryInfo(context.Background(), ExampleCountryCode, nil)
	if err != nil {
		t.Fatal(err)
	}
	if country.IsoAlpha2 == nil || *country.IsoAlpha2 == "" {
		t.Fatal("empty country code")
	}
}

func TestLive_InvalidKey(t *testing.T) {
	if os.Getenv("BIGDATACLOUD_API_KEY") == "" || os.Getenv("BIGDATACLOUD_LIVE") != "1" {
		t.Skip("Set BIGDATACLOUD_API_KEY and BIGDATACLOUD_LIVE=1 to run live integration tests.")
	}
	c, err := NewClient("INVALID")
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.IpGeolocation.Get(context.Background(), ExampleIP, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 403 || apiErr.Kind != KindInvalidKey {
		t.Fatalf("expected HTTP 403 invalid key, got %v", err)
	}
	if apiErr.Description == "" {
		t.Fatal("expected a description")
	}
}
