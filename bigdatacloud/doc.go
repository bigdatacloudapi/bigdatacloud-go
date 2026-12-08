// Package bigdatacloud is the official Go client for the BigDataCloud REST API.
//
// The client covers the public keyed endpoints for IP geolocation, network
// engineering, phone and email verification, and reverse geocoding. Create one
// client and reuse it. It is safe for concurrent use.
//
//	client, err := bigdatacloud.NewClientFromEnvironment()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	geo, err := client.IpGeolocation.Get(ctx, bigdatacloud.ExampleIP, nil)
//
// The API key is read from BIGDATACLOUD_API_KEY and sent in the x-bdc-key
// header. It is never written to the query string.
package bigdatacloud
