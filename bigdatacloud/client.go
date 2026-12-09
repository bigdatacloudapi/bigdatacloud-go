package bigdatacloud

import (
	"context"
	"errors"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"
)

const (
	defaultTimeout   = 30 * time.Second
	maxResponseBytes = 32 << 20
	maxBackoff       = 2 * time.Second
)

// secret keeps the API key out of fmt output. A copied Client value prints
// this pointer as an address, including with %+v and %#v.
type secret struct{ v string }

// Client is the BigDataCloud API client. Create it with NewClient or
// NewClientFromEnvironment and reuse it. It is safe for concurrent use.
//
// The API key is not included in fmt output or JSON encoding.
type Client struct {
	apiKey     *secret
	baseURL    string
	http       *http.Client
	maxRetries int
	retryBase  time.Duration

	// ownsHTTP is true when NewClient created the transport. Close uses it so
	// a transport supplied with WithHTTPClient is left to its owner.
	ownsHTTP bool

	// IpGeolocation is the IP geolocation group.
	IpGeolocation *IpGeolocationAPI
	// NetworkEngineering is the network engineering group.
	NetworkEngineering *NetworkEngineeringAPI
	// Verification is the phone and email verification group.
	Verification *VerificationAPI
	// ReverseGeocoding is the reverse geocoding group.
	ReverseGeocoding *ReverseGeocodingAPI
}

// String omits the API key.
func (c *Client) String() string { return "bigdatacloud.Client" }

// GoString omits the API key.
func (c *Client) GoString() string { return "bigdatacloud.Client{}" }

// MarshalJSON omits the API key and does not follow the group pointers,
// which point back at this client.
func (c *Client) MarshalJSON() ([]byte, error) {
	return []byte(`{"client":"bigdatacloud"}`), nil
}

type clientOptions struct {
	baseURL    string
	timeout    time.Duration
	maxRetries int
	retryBase  time.Duration
	httpClient *http.Client
}

// Option configures a Client.
type Option func(*clientOptions)

// WithBaseURL sets the API origin. The default is https://api-bdc.net.
// The value must be an absolute https URL with a host. http is accepted only
// for localhost, 127.0.0.1, and ::1.
func WithBaseURL(baseURL string) Option {
	return func(o *clientOptions) { o.baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/") }
}

// WithTimeout sets the HTTP client timeout for the whole attempt, including
// the response body. The default is 30 seconds. Ignored when WithHTTPClient
// supplies the client; that client's own timeout is used instead.
func WithTimeout(timeout time.Duration) Option {
	return func(o *clientOptions) { o.timeout = timeout }
}

// WithMaxRetries sets how many extra attempts follow a network error or any
// HTTP 5xx. The default is 2, so a call is attempted 3 times. Zero disables
// retries. 3xx and 4xx responses, including 429, are not retried.
func WithMaxRetries(n int) Option {
	return func(o *clientOptions) { o.maxRetries = n }
}

// WithHTTPClient uses a shallow copy of the supplied client. The copy does
// not follow redirects, so the API key is never sent to another URL. The
// caller's client is not modified. WithTimeout does not replace the supplied
// client's timeout.
func WithHTTPClient(h *http.Client) Option {
	return func(o *clientOptions) { o.httpClient = h }
}

// NewClient builds a client for apiKey. An empty key, a key containing a
// character outside the printable ASCII range, or a base URL that is not
// https (except loopback http) fails before any request.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	apiKey = strings.TrimSpace(apiKey)
	if err := validateKey(apiKey); err != nil {
		return nil, err
	}
	cfg := clientOptions{
		baseURL:    defaultBaseURL,
		timeout:    defaultTimeout,
		maxRetries: defaultMaxRetries,
		retryBase:  200 * time.Millisecond,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if err := validateBaseURL(cfg.baseURL); err != nil {
		return nil, err
	}
	if cfg.maxRetries < 0 {
		return nil, configErr("maxRetries must be zero or greater")
	}
	if cfg.timeout < 0 {
		return nil, configErr("timeout must be zero or greater")
	}
	httpClient, owns := httpClientFor(cfg)
	c := &Client{
		apiKey:     &secret{v: apiKey},
		baseURL:    cfg.baseURL,
		http:       httpClient,
		maxRetries: cfg.maxRetries,
		retryBase:  cfg.retryBase,
		ownsHTTP:   owns,
	}
	c.IpGeolocation = &IpGeolocationAPI{c: c}
	c.NetworkEngineering = &NetworkEngineeringAPI{c: c}
	c.Verification = &VerificationAPI{c: c}
	c.ReverseGeocoding = &ReverseGeocodingAPI{c: c}
	return c, nil
}

func validateKey(apiKey string) error {
	if apiKey == "" {
		return configErr("api key must not be empty")
	}
	for _, r := range apiKey {
		if r < 0x21 || r > 0x7E {
			return configErr("api key contains a character that is not allowed")
		}
	}
	return nil
}

func validateBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" || u.Hostname() == "" {
		return configErr("base URL must be an absolute https URL")
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return nil
	case "http":
		switch strings.ToLower(u.Hostname()) {
		case "localhost", "127.0.0.1", "::1":
			return nil
		default:
			return configErr("base URL must use https except for a loopback host")
		}
	default:
		return configErr("base URL must use https")
	}
}

func httpClientFor(cfg clientOptions) (*http.Client, bool) {
	if cfg.httpClient == nil {
		return &http.Client{
			Timeout:       cfg.timeout,
			Transport:     ownedTransport(),
			CheckRedirect: refuseRedirect,
		}, true
	}
	clone := *cfg.httpClient
	clone.CheckRedirect = refuseRedirect
	return &clone, false
}

func ownedTransport() *http.Transport {
	if dt, ok := http.DefaultTransport.(*http.Transport); ok {
		return dt.Clone()
	}
	return &http.Transport{Proxy: http.ProxyFromEnvironment, ForceAttemptHTTP2: true}
}

func refuseRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

// NewClientFromEnvironment reads BIGDATACLOUD_API_KEY and returns a client.
func NewClientFromEnvironment(opts ...Option) (*Client, error) {
	key := strings.TrimSpace(os.Getenv("BIGDATACLOUD_API_KEY"))
	if key == "" {
		return nil, configErr("BIGDATACLOUD_API_KEY environment variable is not set")
	}
	return NewClient(key, opts...)
}

// Close closes idle keep-alive connections on the transport this client
// created. A client supplied with WithHTTPClient is not closed.
func (c *Client) Close() {
	if c == nil || !c.ownsHTTP || c.http == nil {
		return
	}
	c.http.CloseIdleConnections()
}

func (c *Client) get(ctx context.Context, endpointPath string, params query, dest any) error {
	if ctx == nil {
		ctx = context.Background()
	}
	for k := range params {
		if strings.EqualFold(k, "key") {
			return configErr("the api key is sent in the x-bdc-key header and cannot be passed as a parameter")
		}
	}
	p, err := normaliseDataPath(endpointPath)
	if err != nil {
		return err
	}
	var raw map[string]string
	if params != nil {
		raw = map[string]string(params)
	}
	attempts := c.maxRetries + 1
	var last *APIError
	for i := 0; i < attempts; i++ {
		if i > 0 {
			if err := c.pause(ctx, p, i); err != nil {
				return err
			}
		}
		body, status, reqErr := c.once(ctx, p, raw)
		if reqErr != nil {
			if errors.Is(reqErr, errBodyTooLarge) {
				return &APIError{Kind: KindServer, StatusCode: status, Endpoint: p, Description: "response is larger than 32 MiB", cause: reqErr}
			}
			if ctx.Err() != nil {
				return c.networkErr(p, ctx.Err())
			}
			last = c.networkErr(p, reqErr)
			continue
		}
		if status >= 300 && status < 400 {
			return &APIError{Kind: KindServer, StatusCode: status, Endpoint: p, Description: "unexpected redirect"}
		}
		if status >= 200 && status < 300 {
			if dest == nil {
				return nil
			}
			if err := decodeResponse(body, dest); err != nil {
				return &APIError{
					Kind:        KindServer,
					Endpoint:    p,
					Description: "could not decode the response",
					cause:       err,
				}
			}
			return nil
		}
		apiErr := c.httpErr(status, p, body)
		if retryableStatus(status) && i < attempts-1 {
			last = apiErr
			continue
		}
		return apiErr
	}
	if last == nil {
		last = c.networkErr(p, errString("request failed"))
	}
	return last
}

var errBodyTooLarge = errors.New("bigdatacloud: response is larger than 32 MiB")

type errString string

func (e errString) Error() string { return string(e) }

func (c *Client) once(ctx context.Context, endpointPath string, params map[string]string) ([]byte, int, error) {
	u, err := url.Parse(c.baseURL + endpointPath)
	if err != nil {
		return nil, 0, err
	}
	q := u.Query()
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set(apiKeyHeader, c.key())
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if int64(len(body)) > maxResponseBytes {
		return nil, resp.StatusCode, errBodyTooLarge
	}
	return body, resp.StatusCode, nil
}

func (c *Client) pause(ctx context.Context, endpointPath string, attempt int) error {
	base := c.retryBase
	if base <= 0 {
		base = time.Millisecond
	}
	shift := attempt - 1
	if shift > 16 {
		shift = 16
	}
	d := base << shift
	if d <= 0 || d > maxBackoff {
		d = maxBackoff
	}
	half := d / 2
	if half < 1 {
		half = 1
	}
	jitter := time.Duration(rand.Int63n(int64(half) + 1))
	if d+jitter > maxBackoff {
		jitter = maxBackoff - d
		if jitter < 0 {
			jitter = 0
		}
	}
	timer := time.NewTimer(d + jitter)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return c.networkErr(endpointPath, ctx.Err())
	case <-timer.C:
		return nil
	}
}

func (c *Client) httpErr(status int, endpoint string, body []byte) *APIError {
	desc := c.redact(describeError(body))
	return &APIError{
		Kind:        classifyStatus(status, desc),
		StatusCode:  status,
		Endpoint:    endpoint,
		Description: desc,
		Body:        c.redact(string(body)),
	}
}

func (c *Client) networkErr(endpoint string, err error) *APIError {
	return networkErr(endpoint, err, c.redact)
}

func (c *Client) key() string {
	if c == nil || c.apiKey == nil {
		return ""
	}
	return c.apiKey.v
}

func (c *Client) redact(s string) string {
	key := c.key()
	if key == "" || s == "" || !strings.Contains(s, key) {
		return s
	}
	return strings.ReplaceAll(s, key, "[redacted]")
}

func normaliseDataPath(endpointPath string) (string, error) {
	endpointPath = strings.TrimSpace(endpointPath)
	if endpointPath == "" {
		return "", configErr("path must not be empty")
	}
	if strings.Contains(endpointPath, "://") || strings.ContainsAny(endpointPath, "?#\\%") {
		return "", configErr("path must be under /data/")
	}
	if !strings.HasPrefix(endpointPath, "/") {
		endpointPath = "/data/" + strings.TrimPrefix(endpointPath, "/")
	}
	cleaned := path.Clean(endpointPath)
	if cleaned != "/data" && !strings.HasPrefix(cleaned, "/data/") {
		return "", configErr("path must be under /data/")
	}
	if cleaned == "/data" {
		return "", configErr("path must name an endpoint under /data/")
	}
	return cleaned, nil
}
