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
	fmt.Printf("%s, %s (%s)\n", s(place.City), s(place.CountryName), s(place.CountryCode))

	fmt.Println("\n=== Reverse geocode with timezone ===")
	withTZ, err := client.ReverseGeocoding.ReverseGeocodeWithTimezone(ctx, bdc.ExampleLatitude, bdc.ExampleLongitude, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s — %s %s\n", s(withTZ.City), s(withTZ.TimeZone.IANATimeID), s(withTZ.TimeZone.UTCOffset))

	fmt.Println("\n=== Timezone by location ===")
	tz, err := client.ReverseGeocoding.GetTimezoneByLocation(ctx, bdc.ExampleLatitude, bdc.ExampleLongitude, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s %s %s\n", s(tz.IANATimeID), s(tz.DisplayName), s(tz.LocalTime))
}

func s(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
