// BigDataCloud — IP Geolocation Sample
// Run: BIGDATACLOUD_API_KEY=your-key go run samples/ip_geolocation/main.go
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

	// 1. IP Geolocation
	fmt.Println("=== IP Geolocation ===")
	geo, err := client.IPGeolocation.Get(ctx, "1.1.1.1", "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("IP:           %s\n", geo.IP)
	fmt.Printf("City:         %s\n", geo.Location.City)
	fmt.Printf("Subdivision:  %s\n", geo.Location.PrincipalSubdivision)
	fmt.Printf("Country:      %s (%s)\n", geo.Country.Name, geo.Country.IsoAlpha2)
	fmt.Printf("Organisation: %s\n", geo.Network.Organisation)
	fmt.Printf("BGP Prefix:   %s\n", geo.Network.BGPPrefix)

	// 2. With Confidence Area
	fmt.Println("\n=== IP Geolocation with Confidence Area ===")
	geoArea, err := client.IPGeolocation.GetWithConfidenceArea(ctx, "1.1.1.1", "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("City:         %s, %s\n", geoArea.Location.City, geoArea.Country.Name)
	fmt.Printf("Confidence:   %s\n", geoArea.Confidence)
	polygons := bdc.SplitIntoPolygons(geoArea.ConfidenceArea)
	fmt.Printf("Total points: %d\n", len(geoArea.ConfidenceArea))
	fmt.Printf("Polygons:     %d\n", len(polygons))
	for i, ring := range polygons {
		fmt.Printf("  Ring %d: %d points\n", i+1, len(ring))
	}

	// 3. Full with Hazard Report
	fmt.Println("\n=== Full Geolocation + Hazard Report ===")
	full, err := client.IPGeolocation.GetFull(ctx, "185.220.101.1", "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("IP:            %s\n", full.IP)
	fmt.Printf("City:          %s, %s\n", full.Location.City, full.Country.Name)
	fmt.Printf("Threat:        %s\n", full.SecurityThreat)
	fmt.Printf("Is Tor:        %v\n", full.HazardReport.IsKnownAsTorServer)
	fmt.Printf("Hosting Score: %d/10\n", full.HazardReport.HostingLikelihood)

	// 4. Country by IP
	fmt.Println("\n=== Country by IP ===")
	country, err := client.IPGeolocation.GetCountryByIP(ctx, "8.8.8.8", "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("Country:  %s (%s)\n", country.Country.Name, country.Country.IsoAlpha2)
	fmt.Printf("Currency: %s — %s\n", country.Country.Currency.Code, country.Country.Currency.Name)
	fmt.Printf("Calling:  +%s\n", country.Country.CallingCode)

	// 5. Timezone by IP
	fmt.Println("\n=== Timezone by IP ===")
	tz, err := client.IPGeolocation.GetTimezoneByIP(ctx, "203.10.76.1")
	if err != nil { log.Fatal(err) }
	fmt.Printf("IANA ID:    %s\n", tz.IANATimeID)
	fmt.Printf("Offset:     %s\n", tz.UTCOffset)
	fmt.Printf("Local Time: %s\n", tz.LocalTime)

	// 6. User Agent
	fmt.Println("\n=== User Agent ===")
	ua, err := client.IPGeolocation.ParseUserAgent(ctx,
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1")
	if err != nil { log.Fatal(err) }
	fmt.Printf("Device:  %s\n", ua.Device)
	fmt.Printf("OS:      %s\n", ua.OS)
	fmt.Printf("Browser: %s\n", ua.UserAgent)
	fmt.Printf("Mobile:  %v\n", ua.IsMobile)

	// 7. User Risk
	fmt.Println("\n=== User Risk ===")
	risk, err := client.IPGeolocation.GetUserRisk(ctx, "1.1.1.1")
	if err != nil { log.Fatal(err) }
	fmt.Printf("Risk:        %s\n", risk.Risk)
	fmt.Printf("Description: %s\n", risk.Description)

	// 8. Country Info
	fmt.Println("\n=== Country Info (AU) ===")
	info, err := client.IPGeolocation.GetCountryInfo(ctx, "AU", "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("Name:      %s (%s)\n", info.Name, info.IsoAlpha2)
	fmt.Printf("Full:      %s\n", info.IsoNameFull)
	fmt.Printf("Region:    %s\n", info.UnRegion)
	fmt.Printf("WB Income: %s\n", info.WBIncomeLevel.Value)
	fmt.Printf("Flag:      %s\n", info.CountryFlagEmoji)

	// 9. All Countries
	fmt.Println("\n=== All Countries (first 3) ===")
	countries, err := client.IPGeolocation.GetAllCountries(ctx, "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("Total countries: %d\n", len(countries))
	for i, c := range countries {
		if i >= 3 { break }
		fmt.Printf("  %s — %s (%s)\n", c.IsoAlpha2, c.Name, c.Currency.Code)
	}

	// 10. ASN Info (short)
	fmt.Println("\n=== ASN Info (short) ===")
	asn, err := client.IPGeolocation.GetASNInfo(ctx, "AS13335", "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("ASN:          %s (%d)\n", asn.ASN, asn.ASNNumeric)
	fmt.Printf("Organisation: %s\n", asn.Organisation)
	fmt.Printf("Registry:     %s\n", asn.Registry)
	fmt.Printf("IPv4 Addrs:   %d\n", asn.TotalIPv4Addresses)
	fmt.Printf("Rank:         %s\n", asn.RankText)

	// 11. Network by IP
	fmt.Println("\n=== Network by IP ===")
	netByIP, err := client.IPGeolocation.GetNetworkByIP(ctx, "8.8.8.8", "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("BGP Prefix:   %s\n", netByIP.BGPPrefix)
	fmt.Printf("Organisation: %s\n", netByIP.Organisation)
	fmt.Printf("Registry:     %s\n", netByIP.Registry)
	fmt.Printf("Country:      %s\n", netByIP.RegisteredCountryName)
	fmt.Printf("Carriers:     %d\n", len(netByIP.Carriers))

	// 12. Timezone by IANA ID
	fmt.Println("\n=== Timezone by IANA ID ===")
	tzByID, err := client.IPGeolocation.GetTimezoneByIANAID(ctx, "Australia/Adelaide")
	if err != nil { log.Fatal(err) }
	fmt.Printf("IANA ID:    %s\n", tzByID.IANATimeID)
	fmt.Printf("Display:    %s\n", tzByID.DisplayName)
	fmt.Printf("UTC Offset: %s\n", tzByID.UTCOffset)
	fmt.Printf("Local Time: %s\n", tzByID.LocalTime)

	// 13. Timezone by IP (already shown above — shown again for completeness)
	fmt.Println("\n=== Timezone by IP ===")
	tzByIP, err := client.IPGeolocation.GetTimezoneByIP(ctx, "203.10.76.1")
	if err != nil { log.Fatal(err) }
	fmt.Printf("IANA ID:    %s\n", tzByIP.IANATimeID)
	fmt.Printf("Offset:     %s\n", tzByIP.UTCOffset)
	fmt.Printf("Local Time: %s\n", tzByIP.LocalTime)
}
