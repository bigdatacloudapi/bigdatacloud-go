// Phone and email verification sample. Every method in the group is called.
//
//	BIGDATACLOUD_API_KEY=your-key go run samples/verification/main.go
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

	fmt.Println("=== Phone validation ===")
	phone, err := client.Verification.ValidatePhone(ctx, bdc.ExamplePhone, bdc.ExamplePhoneCountry, &bdc.LanguageOptions{LocalityLanguage: "en"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("valid %s  e164 %s  type %s  country %s\n", yn(phone.IsValid), s(phone.E164Format), s(phone.LineType), s(phone.Country.Name))

	fmt.Println("\n=== Phone validation by IP ===")
	byIP, err := client.Verification.ValidatePhoneByIp(ctx, bdc.ExamplePhone, &bdc.PhoneByIPOptions{
		IP: bdc.ExampleIP, LocalityLanguage: "en",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("valid %s  e164 %s  country %s\n", yn(byIP.IsValid), s(byIP.E164Format), s(byIP.Country.Name))

	fmt.Println("\n=== Email verification ===")
	email, err := client.Verification.VerifyEmail(ctx, bdc.ExampleEmail)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s valid %s disposable %s\n", s(email.InputData), yn(email.IsValid), yn(email.IsDisposable))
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
