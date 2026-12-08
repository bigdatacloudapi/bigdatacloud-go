package bigdatacloud

import (
	"context"
	"errors"
	"testing"
)

func TestIPv6AddressCounts(t *testing.T) {
	ctx := context.Background()

	t.Run("confidence", func(t *testing.T) {
		body := readFixture(t, "ipv6-with-confidence")
		c, _ := newClientServer(t, 200, body, 0)
		geo, err := c.IpGeolocation.GetWithConfidenceArea(ctx, "2001:db8:4860::8888", nil)
		if err != nil {
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("decode error is not *APIError: %T %v", err, err)
			}
			t.Fatal(err)
		}
		assertCount(t, geo.Network.TotalAddresses, "4835703278458516698824704")
	})

	t.Run("cidr", func(t *testing.T) {
		body := readFixture(t, "ipv6-network-by-cidr")
		c, _ := newClientServer(t, 200, body, 0)
		got, err := c.NetworkEngineering.GetNetworksByCidr(ctx, "2001:db8::/32", nil)
		if err != nil {
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("decode error is not *APIError: %T %v", err, err)
			}
			t.Fatal(err)
		}
		if len(got.Networks) != 2 {
			t.Fatalf("networks %d", len(got.Networks))
		}
		assertCount(t, got.Networks[0].TotalAnnounced, "39614081257132168796771975168")
		assertCount(t, got.Networks[0].Size, "39614081257132168796771975168")
		assertCount(t, got.Networks[1].TotalAddresses, "39614081257132168796771975168")
	})
}

func assertCount(t *testing.T, n *BigCount, want string) {
	t.Helper()
	if n == nil {
		t.Fatalf("count is nil, want %s", want)
	}
	if n.String() != want {
		t.Fatalf("count %s, want %s", n.String(), want)
	}
	if n.String() == "0" && want != "0" {
		t.Fatalf("silent zero for %s", want)
	}
}
