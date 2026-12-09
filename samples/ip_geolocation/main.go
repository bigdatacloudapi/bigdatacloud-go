// IP geolocation sample. Every method in the group is called.
//
//	BIGDATACLOUD_API_KEY=your-key go run samples/ip_geolocation/main.go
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
	lang := &bdc.LanguageOptions{LocalityLanguage: "en"}
	ref := int64(0)
	utc := &bdc.UtcOptions{UtcReference: &ref}

	fmt.Println("=== IP geolocation ===")
	geo, err := client.IpGeolocation.Get(ctx, bdc.ExampleIP, lang)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("IP:           %s\n", s(geo.IP))
	fmt.Printf("City:         %s\n", s(geo.Location.City))
	fmt.Printf("Country:      %s (%s)\n", s(geo.Country.Name), s(geo.Country.IsoAlpha2))
	fmt.Printf("Organisation: %s\n", s(geo.Network.Organisation))

	fmt.Println("\n=== With confidence area ===")
	area, err := client.IpGeolocation.GetWithConfidenceArea(ctx, bdc.ExampleIP, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Confidence: %s\n", s(area.Confidence))
	for i, ring := range bdc.SplitIntoPolygons(area.ConfidenceArea) {
		fmt.Printf("  Ring %d: %d points\n", i+1, len(ring))
	}

	fmt.Println("\n=== Full geolocation and hazard report ===")
	full, err := client.IpGeolocation.GetFull(ctx, bdc.ExampleIP, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Threat:   %s\n", s(full.SecurityThreat))
	fmt.Printf("Anycast:  %s\n", yn(full.HazardReport.IsAnycast))
	fmt.Printf("Hosting:  %s\n", num(full.HazardReport.HostingLikelihood))

	fmt.Println("\n=== Country by IP ===")
	country, err := client.IpGeolocation.GetCountryByIp(ctx, bdc.ExampleIP, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s (%s) %s\n", s(country.Country.Name), s(country.Country.IsoAlpha2), s(country.Country.CallingCode))

	fmt.Println("\n=== Country info ===")
	info, err := client.IpGeolocation.GetCountryInfo(ctx, bdc.ExampleCountryCode, lang)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s — %s\n", s(info.Name), s(info.IsoNameFull))

	fmt.Println("\n=== Hazard report ===")
	hazard, err := client.IpGeolocation.GetHazardReport(ctx, bdc.ExampleIP)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("VPN: %s  Tor: %s  Anycast: %s\n", yn(hazard.IsKnownAsVpn), yn(hazard.IsKnownAsTorServer), yn(hazard.IsAnycast))

	fmt.Println("\n=== User risk ===")
	risk, err := client.IpGeolocation.GetUserRisk(ctx, bdc.ExampleIP)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s — %s\n", s(risk.Risk), s(risk.Description))

	fmt.Println("\n=== Network by IP ===")
	network, err := client.IpGeolocation.GetNetworkByIp(ctx, bdc.ExampleIP, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s %s\n", s(network.BGPPrefix), s(network.Organisation))

	fmt.Println("\n=== Timezone by IP ===")
	tz, err := client.IpGeolocation.GetTimezoneByIp(ctx, bdc.ExampleIP, utc)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s %s\n", s(tz.IANATimeID), s(tz.UTCOffset))

	fmt.Println("\n=== Timezone by IANA id ===")
	byID, err := client.IpGeolocation.GetTimezoneByIanaId(ctx, bdc.ExampleTimeZone, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s %s\n", s(byID.DisplayName), s(byID.LocalTime))

	fmt.Println("\n=== User agent ===")
	ua, err := client.IpGeolocation.ParseUserAgent(ctx, "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 Version/17.0 Safari/605.1.15")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s on %s (mobile %s)\n", s(ua.UserAgent), s(ua.Device), yn(ua.IsMobile))

	fmt.Println("\n=== ASN info ===")
	asn, err := client.IpGeolocation.GetAsnInfo(ctx, bdc.ExampleASN, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s %s rank %s\n", s(asn.ASN), s(asn.Organisation), s(asn.RankText))
}

func s(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func yn(v *bool) string {
	if v == nil {
		return "unknown"
	}
	if *v {
		return "yes"
	}
	return "no"
}

func num(v *int64) string {
	if v == nil {
		return "unknown"
	}
	return strconv.FormatInt(*v, 10)
}
