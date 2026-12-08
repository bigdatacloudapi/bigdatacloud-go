package bigdatacloud

import "context"

// VerificationAPI is the phone and email verification group.
type VerificationAPI struct{ c *Client }

// VerifyEmail checks syntax, the mail server, and whether the domain is disposable.
func (a *VerificationAPI) VerifyEmail(ctx context.Context, emailAddress string) (*EmailVerificationResponse, error) {
	if err := requireText("emailAddress", emailAddress); err != nil {
		return nil, err
	}
	q := query{}
	q.str("emailAddress", emailAddress)
	var out EmailVerificationResponse
	if err := a.c.get(ctx, "email-verify", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ValidatePhone validates a phone number in a known country.
// countryCode is required. Nil opts omits localityLanguage.
func (a *VerificationAPI) ValidatePhone(ctx context.Context, number, countryCode string, opts *LanguageOptions) (*PhoneValidationResponse, error) {
	if err := requireText("number", number); err != nil {
		return nil, err
	}
	if err := requireText("countryCode", countryCode); err != nil {
		return nil, err
	}
	q := query{}
	q.str("number", number)
	q.str("countryCode", countryCode)
	q.language(opts)
	var out PhoneValidationResponse
	if err := a.c.get(ctx, "phone-number-validate", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ValidatePhoneByIp validates a phone number, using ip for the country when set.
// An empty IP is omitted. Pass the end user's address when calling from a server.
func (a *VerificationAPI) ValidatePhoneByIp(ctx context.Context, number string, opts *PhoneByIPOptions) (*PhoneValidationResponse, error) {
	if err := requireText("number", number); err != nil {
		return nil, err
	}
	q := query{}
	q.str("number", number)
	if opts != nil {
		q.str("ip", opts.IP)
		q.str("localityLanguage", opts.LocalityLanguage)
	}
	var out PhoneValidationResponse
	if err := a.c.get(ctx, "phone-number-validate-by-ip", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
