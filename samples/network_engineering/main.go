// BigDataCloud — Network Engineering Sample
// Run: BIGDATACLOUD_API_KEY=your-key go run samples/network_engineering/main.go
package main

import (
	"context"
	"fmt"
	"log"

	bdc "github.com/bigdatacloudapi/bigdatacloud-go/bigdatacloud"
)

func main() {
	client, err := bdc.NewClientFromEnvironment()
	if err != nil { log.Fatal(err) }
	defer client.Close()
	ctx := context.Background()

	// 1. ASN Info Full
	fmt.Println("=== ASN Info Extended (AS13335) ===")
	asn, err := client.NetworkEngineering.GetASNInfoFull(ctx, "AS13335", "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("ASN:              %s\n", asn.ASN)
	fmt.Printf("Organisation:     %s\n", asn.Organisation)
	fmt.Printf("Total Receiving:  %d\n", asn.TotalReceivingFrom)
	fmt.Printf("Total Transit To: %d\n", asn.TotalTransitTo)
	fmt.Printf("IPv4 Addresses:   %d\n", asn.TotalIPv4Addresses)
	fmt.Printf("Rank:             %s\n", asn.RankText)
	if len(asn.ReceivingFrom) > 0 {
		fmt.Println("Upstream providers (top 3):")
		for i, peer := range asn.ReceivingFrom {
			if i >= 3 { break }
			fmt.Printf("  %s — %s (%s)\n", peer.ASN, peer.Organisation, peer.RegisteredCountry)
		}
	}

	// 2. Receiving From (paginated)
	fmt.Println("\n=== ASN Receiving From (page 1) ===")
	rf, err := client.NetworkEngineering.GetReceivingFrom(ctx, "AS13335", 5, 0, "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("Total: %d\n", rf.TotalReceivingFrom)
	for _, peer := range rf.ReceivingFrom {
		fmt.Printf("  %s — %s\n", peer.ASN, peer.Organisation)
	}

	// 3. BGP Prefixes
	fmt.Println("\n=== BGP Prefixes (AS13335, first 5) ===")
	prefixes, err := client.NetworkEngineering.GetBGPPrefixes(ctx, "AS13335", true, 5, 0)
	if err != nil { log.Fatal(err) }
	fmt.Printf("Total: %d\n", prefixes.Total)
	for _, p := range prefixes.Prefixes {
		fmt.Printf("  %s  %s — %s\n", p.BGPPrefix, p.BGPPrefixNetworkAddress, p.BGPPrefixLastAddress)
	}

	// 4. Networks by CIDR
	fmt.Println("\n=== Networks by CIDR ===")
	net, err := client.NetworkEngineering.GetNetworksByCIDR(ctx, "1.1.1.0/24", "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("CIDR:   %s\n", net.CIDR)
	fmt.Printf("Parent: %s\n", net.Parent)
	if net.Network != nil {
		fmt.Printf("Organisation: %s\n", net.Network.Organisation)
		fmt.Printf("Registry:     %s\n", net.Network.Registry)
		fmt.Printf("Country:      %s\n", net.Network.RegisteredCountryName)
	}

	// 5. ASN Rank List
	fmt.Println("\n=== Top 5 ASNs by IPv4 Space ===")
	ranks, err := client.NetworkEngineering.GetASNRankList(ctx, 5, 0)
	if err != nil { log.Fatal(err) }
	fmt.Printf("Total ASNs: %d\n", ranks.Total)
	for _, a := range ranks.ASNs {
		fmt.Printf("  #%d %s — %s (%s) — %d IPs\n", a.Rank, a.ASN, a.Organisation, a.RegisteredCountry, a.TotalIPv4Addresses)
	}

	// 6. Tor Exit Nodes
	fmt.Println("\n=== Tor Exit Nodes (first 5) ===")
	tor, err := client.NetworkEngineering.GetTorExitNodes(ctx, 5, 0)
	if err != nil { log.Fatal(err) }
	fmt.Printf("Total active nodes: %d\n", tor.Total)
	for _, node := range tor.Nodes {
		fmt.Printf("  %s — %s (%s)\n", node.IP, node.CountryName, node.CountryCode)
	}
}
