// BigDataCloud — Phone & Email Verification Sample
// Run: BIGDATACLOUD_API_KEY=your-key go run samples/verification/main.go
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

	// 1. Phone Validation
	fmt.Println("=== Phone Validation ===")
	phone, err := client.Verification.ValidatePhone(ctx, "+61412345678", "AU")
	if err != nil { log.Fatal(err) }
	fmt.Printf("Valid:         %v\n", phone.IsValid)
	fmt.Printf("E.164:         %s\n", phone.E164Format)
	fmt.Printf("International: %s\n", phone.InternationalFormat)
	fmt.Printf("National:      %s\n", phone.NationalFormat)
	fmt.Printf("Line Type:     %s\n", phone.LineType)
	fmt.Printf("Country:       %s (%s)\n", phone.Country.Name, phone.Country.IsoAlpha2)

	// 2. Phone Validation (invalid number)
	fmt.Println("\n=== Phone Validation (invalid number) ===")
	invalid, err := client.Verification.ValidatePhone(ctx, "+61199999999", "AU")
	if err != nil { log.Fatal(err) }
	fmt.Printf("Valid:     %v\n", invalid.IsValid)
	fmt.Printf("E.164:     %s\n", invalid.E164Format)
	fmt.Printf("Line Type: %s\n", invalid.LineType)

	// 3. Phone by IP (pass end user's IP — never server IP)
	fmt.Println("\n=== Phone Validation by IP ===")
	byIP, err := client.Verification.ValidatePhoneByIP(ctx, "+442012345678", "8.8.8.8")
	if err != nil { log.Fatal(err) }
	fmt.Printf("Valid:     %v\n", byIP.IsValid)
	fmt.Printf("E.164:     %s\n", byIP.E164Format)
	fmt.Printf("Line Type: %s\n", byIP.LineType)
	fmt.Printf("Country:   %s\n", byIP.Country.Name)

	// 4. Email Verification
	fmt.Println("\n=== Email Verification ===")
	email, err := client.Verification.VerifyEmail(ctx, "user@bigdatacloud.com")
	if err != nil { log.Fatal(err) }
	fmt.Printf("Input:          %s\n", email.InputData)
	fmt.Printf("Valid:          %v\n", email.IsValid)
	fmt.Printf("Syntax Valid:   %v\n", email.IsSyntaxValid)
	fmt.Printf("Mail Server:    %v\n", email.IsMailServerDefined)
	fmt.Printf("Spammer Domain: %v\n", email.IsKnownSpammerDomain)
	fmt.Printf("Disposable:     %v\n", email.IsDisposable)

	// 5. Disposable email
	fmt.Println("\n=== Email Verification (disposable) ===")
	disp, err := client.Verification.VerifyEmail(ctx, "test@mailinator.com")
	if err != nil { log.Fatal(err) }
	fmt.Printf("Valid:      %v\n", disp.IsValid)
	fmt.Printf("Disposable: %v\n", disp.IsDisposable)
}
