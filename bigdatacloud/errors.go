package bigdatacloud

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// ErrorKind classifies a client or API failure. The values are stable.
type ErrorKind string

const (
	KindConfiguration  ErrorKind = "Configuration"
	KindInvalidKey     ErrorKind = "InvalidKey"
	KindQuotaExceeded  ErrorKind = "QuotaExceeded"
	KindAccessDenied   ErrorKind = "AccessDenied"
	KindNotFound       ErrorKind = "NotFound"
	KindInvalidRequest ErrorKind = "InvalidRequest"
	KindServer         ErrorKind = "Server"
	KindNetwork        ErrorKind = "Network"
)

// Sentinel errors for errors.Is. APIError unwraps to the sentinel for its Kind.
var (
	ErrConfiguration  = errors.New("bigdatacloud: configuration error")
	ErrInvalidKey     = errors.New("bigdatacloud: invalid api key")
	ErrQuotaExceeded  = errors.New("bigdatacloud: quota exceeded")
	ErrAccessDenied   = errors.New("bigdatacloud: access denied")
	ErrNotFound       = errors.New("bigdatacloud: not found")
	ErrInvalidRequest = errors.New("bigdatacloud: invalid request")
	ErrServer         = errors.New("bigdatacloud: server error")
	ErrNetwork        = errors.New("bigdatacloud: network error")
)

// APIError is the error type returned by the client. The API key is never
// included in Error, Description, or Body.
type APIError struct {
	Kind        ErrorKind
	StatusCode  int
	Endpoint    string
	Description string
	Body        string
	cause       error
}

func (e *APIError) Error() string {
	msg := "bigdatacloud: " + string(e.Kind)
	if e.StatusCode != 0 {
		msg += fmt.Sprintf(" (%d)", e.StatusCode)
	}
	if e.Endpoint != "" {
		msg += " " + e.Endpoint
	}
	if e.Description != "" {
		msg += ": " + e.Description
	}
	return msg
}

// Unwrap returns the sentinel for Kind and, for network failures, the
// underlying transport error. errors.Is matches either.
func (e *APIError) Unwrap() []error {
	var out []error
	if s := sentinelFor(e.Kind); s != nil {
		out = append(out, s)
	}
	if e.cause != nil {
		out = append(out, e.cause)
	}
	return out
}

func sentinelFor(kind ErrorKind) error {
	switch kind {
	case KindConfiguration:
		return ErrConfiguration
	case KindInvalidKey:
		return ErrInvalidKey
	case KindQuotaExceeded:
		return ErrQuotaExceeded
	case KindAccessDenied:
		return ErrAccessDenied
	case KindNotFound:
		return ErrNotFound
	case KindInvalidRequest:
		return ErrInvalidRequest
	case KindServer:
		return ErrServer
	case KindNetwork:
		return ErrNetwork
	default:
		return nil
	}
}

func configErr(msg string) error {
	return &APIError{Kind: KindConfiguration, Description: msg}
}

func networkErr(endpoint string, err error, redact func(string) string) *APIError {
	desc := ""
	if err != nil {
		desc = stripQuery(err.Error())
		if redact != nil {
			desc = redact(desc)
		}
	}
	return &APIError{Kind: KindNetwork, Endpoint: endpoint, Description: desc, cause: err}
}

// stripQuery removes the query string from any URL in an error. The query can
// carry the caller's IP address or email address.
var requestQuery = regexp.MustCompile(`\?[^"'\s]*`)

func stripQuery(s string) string {
	return requestQuery.ReplaceAllString(s, "")
}

const (
	genericKeyDenied      = "access denied or your quota limit has been exceeded"
	genericKeyDeniedShort = "access denied or your quota limit has exceeded"
)

func classifyStatus(status int, description string) ErrorKind {
	switch status {
	case 403:
		d := normaliseDescription(description)
		switch {
		case strings.Contains(d, "monthly") && strings.Contains(d, "reached"):
			return KindQuotaExceeded
		case strings.Contains(d, genericKeyDenied), strings.Contains(d, genericKeyDeniedShort):
			return KindInvalidKey
		default:
			return KindAccessDenied
		}
	case 404:
		return KindNotFound
	case 400, 401, 405, 406:
		// The API does not send HTTP 401. 401, 405, and 406 appear in the
		// body's status field of an HTTP 400. A real HTTP 401 is still an
		// invalid request, not a bad key.
		return KindInvalidRequest
	default:
		if status >= 400 && status < 500 {
			return KindInvalidRequest
		}
		return KindServer
	}
}

func normaliseDescription(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, ",", " ")
	return strings.Join(strings.Fields(s), " ")
}

func retryableStatus(status int) bool {
	return status >= 500 && status <= 599
}

func describeError(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	var payload struct {
		Description string `json:"description"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return ""
	}
	return payload.Description
}
