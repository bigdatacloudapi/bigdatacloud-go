//lint:file-ignore SA1019 deprecated aliases are exercised on purpose

package bigdatacloud

import (
	"context"
	"testing"
)

func TestDeprecatedAliases_HitCanonicalPaths(t *testing.T) {
	ctx := context.Background()
	body := []byte(`{}`)
	c, rec := newClientServer(t, 200, body, 0)
	checks := []struct {
		path string
		call func() error
	}{
		{"/data/country-by-ip", func() error { _, err := c.IpGeolocation.GetCountryByIP(ctx, ExampleIP, "en"); return err }},
		{"/data/network-by-ip", func() error { _, err := c.IpGeolocation.GetNetworkByIP(ctx, ExampleIP, "en"); return err }},
		{"/data/timezone-by-ip", func() error { _, err := c.IpGeolocation.GetTimezoneByIP(ctx, ExampleIP); return err }},
		{"/data/timezone-info", func() error { _, err := c.IpGeolocation.GetTimezoneByIANAID(ctx, ExampleTimeZone); return err }},
		{"/data/asn-info", func() error { _, err := c.IpGeolocation.GetASNInfo(ctx, ExampleASN, "en"); return err }},
		{"/data/asn-info-full", func() error { _, err := c.NetworkEngineering.GetASNInfoFull(ctx, ExampleASN, "en"); return err }},
		{"/data/prefixes-list", func() error { _, err := c.NetworkEngineering.GetBGPPrefixes(ctx, ExampleASN, true, 10, 0); return err }},
		{"/data/network-by-cidr", func() error { _, err := c.NetworkEngineering.GetNetworksByCIDR(ctx, ExampleCIDR, "en"); return err }},
		{"/data/asn-rank-list", func() error { _, err := c.NetworkEngineering.GetASNRankList(ctx, 10, 0); return err }},
		{"/data/phone-number-validate-by-ip", func() error {
			_, err := c.Verification.ValidatePhoneByIP(ctx, ExamplePhone, ExampleIP)
			return err
		}},
	}
	for _, tc := range checks {
		if err := tc.call(); err != nil {
			t.Fatal(tc.path, err)
		}
	}
	hits := rec.snapshot()
	if len(hits) != len(checks) {
		t.Fatalf("hits %d", len(hits))
	}
	for i, tc := range checks {
		if hits[i].path != tc.path {
			t.Fatalf("hit %d path %s want %s", i, hits[i].path, tc.path)
		}
		assertNoKeyInURL(t, hits[i])
	}
	if _, err := c.Verification.ValidatePhoneByIP(ctx, ExamplePhone, ""); err == nil {
		t.Fatal("empty ip must still be rejected by the deprecated alias")
	}
}
