package bigdatacloud

// PhoneValidationResponse is returned by ValidatePhone.
type PhoneValidationResponse struct {
	IsValid             bool        `json:"isValid"`
	E164Format          string      `json:"e164Format"`
	InternationalFormat string      `json:"internationalFormat"`
	NationalFormat      string      `json:"nationalFormat"`
	LineType            string      `json:"lineType"`
	Location            string      `json:"location"`
	Country             CountryInfo `json:"country"`
}

// PhoneValidationByIPResponse is returned by ValidatePhoneByIP.
type PhoneValidationByIPResponse struct {
	IsValid             bool        `json:"isValid"`
	E164Format          string      `json:"e164Format"`
	InternationalFormat string      `json:"internationalFormat"`
	NationalFormat      string      `json:"nationalFormat"`
	LineType            string      `json:"lineType"`
	Location            string      `json:"location"`
	Country             CountryInfo `json:"country"`
}

// EmailVerificationResponse is returned by VerifyEmail.
type EmailVerificationResponse struct {
	InputData              string `json:"inputData"`
	IsValid                bool   `json:"isValid"`
	IsSyntaxValid          bool   `json:"isSyntaxValid"`
	IsMailServerDefined    bool   `json:"isMailServerDefined"`
	IsKnownSpammerDomain   bool   `json:"isKnownSpammerDomain"`
	IsDisposable           bool   `json:"isDisposable"`
	IsValidForReceiving    bool   `json:"isValidForReceiving"`
}
