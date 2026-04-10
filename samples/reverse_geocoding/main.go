// BigDataCloud — Reverse Geocoding Sample
// Run: BIGDATACLOUD_API_KEY=your-key go run samples/reverse_geocoding/main.go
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

	// 1. Reverse Geocode
	fmt.Println("=== Reverse Geocode ===")
	r, err := client.ReverseGeocoding.ReverseGeocode(ctx, -33.8688, 151.2093, "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("City:        %s\n", r.City)
	fmt.Printf("Locality:    %s\n", r.Locality)
	fmt.Printf("Subdivision: %s (%s)\n", r.PrincipalSubdivision, r.PrincipalSubdivisionCode)
	fmt.Printf("Country:     %s (%s)\n", r.CountryName, r.CountryCode)
	fmt.Printf("Postcode:    %s\n", r.Postcode)
	fmt.Printf("Plus Code:   %s\n", r.PlusCode)
	fmt.Println("Administrative hierarchy:")
	for _, area := range r.LocalityInfo.Administrative {
		fmt.Printf("  Level %d: %s (%s)\n", area.AdminLevel, area.Name, area.IsoCode)
	}

	// 2. With Timezone
	fmt.Println("\n=== Reverse Geocode with Timezone ===")
	rt, err := client.ReverseGeocoding.ReverseGeocodeWithTimezone(ctx, 35.6762, 139.6503, "en")
	if err != nil { log.Fatal(err) }
	fmt.Printf("City:       %s\n", rt.City)
	fmt.Printf("Country:    %s\n", rt.CountryName)
	fmt.Printf("Timezone:   %s\n", rt.TimeZone.IANATimeID)
	fmt.Printf("UTC Offset: %s\n", rt.TimeZone.UTCOffset)
	fmt.Printf("Local Time: %s\n", rt.TimeZone.LocalTime)

	// 3. In Japanese
	fmt.Println("\n=== Reverse Geocode in Japanese ===")
	ja, err := client.ReverseGeocoding.ReverseGeocode(ctx, 35.6762, 139.6503, "ja")
	if err != nil { log.Fatal(err) }
	fmt.Printf("City:        %s\n", ja.City)
	fmt.Printf("Subdivision: %s\n", ja.PrincipalSubdivision)
	fmt.Printf("Country:     %s\n", ja.CountryName)

	// 4. Timezone by Location
	fmt.Println("\n=== Timezone by Location ===")
	tz, err := client.ReverseGeocoding.GetTimezoneByLocation(ctx, -33.8688, 151.2093)
	if err != nil { log.Fatal(err) }
	fmt.Printf("IANA ID:    %s\n", tz.IANATimeID)
	fmt.Printf("Display:    %s\n", tz.DisplayName)
	fmt.Printf("UTC Offset: %s\n", tz.UTCOffset)
	fmt.Printf("Local Time: %s\n", tz.LocalTime)
}
