// Reverse geocoding sample. Every method in the group is called.
//
//	BIGDATACLOUD_API_KEY=your-key go run samples/reverse_geocoding/main.go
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
	lang := &bdc.LanguageOptions{LocalityLanguage: "en"}

	fmt.Println("=== Reverse geocode ===")
	place, err := client.ReverseGeocoding.ReverseGeocode(ctx, bdc.ExampleLatitude, bdc.ExampleLongitude, lang)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s, %s (%s)\n", place.City, place.CountryName, place.CountryCode)

	fmt.Println("\n=== Reverse geocode with timezone ===")
	withTZ, err := client.ReverseGeocoding.ReverseGeocodeWithTimezone(ctx, bdc.ExampleLatitude, bdc.ExampleLongitude, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s — %s %s\n", withTZ.City, withTZ.TimeZone.IANATimeID, withTZ.TimeZone.UTCOffset)

	fmt.Println("\n=== Timezone by location ===")
	tz, err := client.ReverseGeocoding.GetTimezoneByLocation(ctx, bdc.ExampleLatitude, bdc.ExampleLongitude, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s %s %s\n", tz.IANATimeID, tz.DisplayName, tz.LocalTime)
}
