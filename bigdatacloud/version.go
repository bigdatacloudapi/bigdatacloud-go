package bigdatacloud

import (
	"fmt"
	"runtime"
)

// Version is the SDK version. It is the single source for the User-Agent.
// Go module tags stay on the v0 path; the release tag for this version is v0.2.0.
const Version = "0.2.0"

// ExampleIP is the sample IPv4 address used by live tests and sample programs.
// It is pending final owner approval. Change this constant to replace it.
const ExampleIP = "54.91.86.70"

// Further sample values used by the sample programs. They match the public docs.
const (
	ExampleASN          = "AS14618"
	ExampleLatitude     = -34.93129
	ExampleLongitude    = 138.59669
	ExampleCIDR         = "8.0.0.0/8"
	ExampleTimeZone     = "Australia/Sydney"
	ExampleEmail        = "support@bigdatacloud.com"
	ExamplePhone        = "201+867-5309"
	ExamplePhoneCountry = "us"
	ExampleCountryCode  = "AU"
)

const (
	defaultBaseURL    = "https://api-bdc.net"
	defaultMaxRetries = 2
	apiKeyHeader      = "x-bdc-key"
)

// userAgent identifies official SDK traffic, for example
// "bigdatacloud-go/0.2.0 (go1.26.0)". The version comes from Version.
var userAgent = fmt.Sprintf("bigdatacloud-go/%s (%s)", Version, runtime.Version())
