// Network engineering sample. Every method in the group is called.
//
//	BIGDATACLOUD_API_KEY=your-key go run samples/network_engineering/main.go
package main

import (
	"context"
	"fmt"
	"log"

	bdc "github.com/bigdatacloudapi/bigdatacloud-go/bigdatacloud"
)

func main() {
	client, err := bdc.NewClientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()
	ctx := context.Background()
	lang := "en"
	page := int64(5)
	var offset int64

	fmt.Println("=== ASN info full ===")
	full, err := client.NetworkEngineering.GetAsnInfoFull(ctx, bdc.ExampleASN, &bdc.AsnFullOptions{LocalityLanguage: lang})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s %s receiving %v transit %v\n", full.ASN, full.Organisation, full.TotalReceivingFrom, full.TotalTransitTo)

	fmt.Println("\n=== Receiving from ===")
	receiving, err := client.NetworkEngineering.GetReceivingFrom(ctx, bdc.ExampleASN, &bdc.PeerPageOptions{
		BatchSize: &page, Offset: &offset, LocalityLanguage: lang,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("page %d of %v\n", len(receiving.ReceivingFrom), receiving.TotalReceivingFrom)

	fmt.Println("\n=== Transit to ===")
	transit, err := client.NetworkEngineering.GetTransitTo(ctx, bdc.ExampleASN, &bdc.PeerPageOptions{
		BatchSize: &page, Offset: &offset, LocalityLanguage: lang,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("page %d of %v\n", len(transit.TransitTo), transit.TotalTransitTo)

	fmt.Println("\n=== ASN rank list ===")
	ranks, err := client.NetworkEngineering.GetAsnRankList(ctx, &bdc.RankListOptions{
		BatchSize: &page, Offset: &offset, Sort: "rank", Order: "asc", LocalityLanguage: lang,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("total %v, this page %d\n", ranks.Total, len(ranks.ASNs))

	fmt.Println("\n=== BGP prefixes ===")
	v4 := true
	prefixes, err := client.NetworkEngineering.GetBgpPrefixes(ctx, &bdc.BgpPrefixOptions{
		Asn: bdc.ExampleASN, IsV4: &v4, BatchSize: &page, Offset: &offset, LocalityLanguage: lang,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("total %v, this page %d\n", prefixes.Total, len(prefixes.Prefixes))

	fmt.Println("\n=== IPv4 address space ===")
	stats, err := client.NetworkEngineering.GetAddressSpaceStatsIpv4(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("addresses %v announced %v bogon %v\n", stats.TotalAddresses, stats.TotalAnnounced, stats.TotalBogon)

	fmt.Println("\n=== Networks by CIDR ===")
	networks, err := client.NetworkEngineering.GetNetworksByCidr(ctx, bdc.ExampleCIDR, &bdc.CidrOptions{LocalityLanguage: lang})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s parent %s organisation %s\n", networks.CIDR, networks.Parent, networks.Network.Organisation)

	fmt.Println("\n=== Tor exit nodes ===")
	nodes, err := client.NetworkEngineering.GetTorExitNodes(ctx, &bdc.TorListOptions{
		BatchSize: &page, Offset: &offset, Sort: "ip", Order: "asc", LocalityLanguage: lang,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("total %v, this page %d\n", nodes.Total, len(nodes.Nodes))
}
