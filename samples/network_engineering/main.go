// Network engineering sample. Every method in the group is called.
//
//	BIGDATACLOUD_API_KEY=your-key go run samples/network_engineering/main.go
package main

import (
	"context"
	"fmt"
	"log"
	"strconv"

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
	fmt.Printf("%s %s receiving %s transit %s\n", s(full.ASN), s(full.Organisation), num(full.TotalReceivingFrom), num(full.TotalTransitTo))

	fmt.Println("\n=== Receiving from ===")
	receiving, err := client.NetworkEngineering.GetReceivingFrom(ctx, bdc.ExampleASN, &bdc.PeerPageOptions{
		BatchSize: &page, Offset: &offset, LocalityLanguage: lang,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("page %d of %s\n", len(receiving.ReceivingFrom), num(receiving.TotalReceivingFrom))

	fmt.Println("\n=== Transit to ===")
	transit, err := client.NetworkEngineering.GetTransitTo(ctx, bdc.ExampleASN, &bdc.PeerPageOptions{
		BatchSize: &page, Offset: &offset, LocalityLanguage: lang,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("page %d of %s\n", len(transit.TransitTo), num(transit.TotalTransitTo))

	fmt.Println("\n=== ASN rank list ===")
	ranks, err := client.NetworkEngineering.GetAsnRankList(ctx, &bdc.RankListOptions{
		BatchSize: &page, Offset: &offset, Sort: "rank", Order: "asc", LocalityLanguage: lang,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("total %s, this page %d\n", num(ranks.Total), len(ranks.ASNs))

	fmt.Println("\n=== BGP prefixes ===")
	v4 := true
	prefixes, err := client.NetworkEngineering.GetBgpPrefixes(ctx, &bdc.BgpPrefixOptions{
		Asn: bdc.ExampleASN, IsV4: &v4, BatchSize: &page, Offset: &offset, LocalityLanguage: lang,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("total %s, this page %d\n", num(prefixes.Total), len(prefixes.Prefixes))

	fmt.Println("\n=== IPv4 address space ===")
	stats, err := client.NetworkEngineering.GetAddressSpaceStatsIpv4(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("addresses %s announced %s bogon %s\n", count(stats.TotalAddresses), count(stats.TotalAnnounced), num(stats.TotalBogon))

	fmt.Println("\n=== Networks by CIDR ===")
	networks, err := client.NetworkEngineering.GetNetworksByCidr(ctx, bdc.ExampleCIDR, &bdc.CidrOptions{LocalityLanguage: lang})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s parent %s organisation %s\n", s(networks.CIDR), s(networks.Parent), s(networks.Network.Organisation))

	fmt.Println("\n=== Tor exit nodes ===")
	nodes, err := client.NetworkEngineering.GetTorExitNodes(ctx, &bdc.TorListOptions{
		BatchSize: &page, Offset: &offset, Sort: "ip", Order: "asc", LocalityLanguage: lang,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("total %s, this page %d\n", num(nodes.Total), len(nodes.Nodes))
}

func s(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func num(v *int64) string {
	if v == nil {
		return "unknown"
	}
	return strconv.FormatInt(*v, 10)
}

func count(v *bdc.BigCount) string {
	if v == nil {
		return "unknown"
	}
	return v.String()
}
