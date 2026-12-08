package bigdatacloud

import (
	"context"
	"encoding/json"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"
)

const defaultTimeout = 30 * time.Second

// Client is the BigDataCloud API client. Create it with NewClient or
// NewClientFromEnvironment and reuse it. It is safe for concurrent use.
type Client struct {
	apiKey     string
	baseURL    string
	http       *http.Client
	maxRetries int
	retryBase  time.Duration

	// ownsHTTP is true when NewClient created http. Close uses it so a
	// transport supplied with WithHTTPClient is left to its owner.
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
func WithBaseURL(baseURL string) Option {
	return func(o *clientOptions) { o.baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/") }
}

// WithTimeout sets the HTTP client timeout. The default is 30 seconds.
// Ignored when WithHTTPClient supplies the transport.
func WithTimeout(timeout time.Duration) Option {
	return func(o *clientOptions) { o.timeout = timeout }
}

// WithMaxRetries sets how many extra attempts follow a network error or
// HTTP 500, 502, 503, or 504. The default is 2. Zero disables retries.
func WithMaxRetries(n int) Option {
	return func(o *clientOptions) { o.maxRetries = n }
}

// WithHTTPClient uses the supplied client for requests. The caller owns its
// timeout and redirect policy. The API key is still set on each request.
func WithHTTPClient(h *http.Client) Option {
	return func(o *clientOptions) { o.httpClient = h }
}

// NewClient builds a client for apiKey. An empty key fails before any request.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, configErr("api key must not be empty")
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
	if cfg.baseURL == "" {
		return nil, configErr("base URL must not be empty")
	}
	if cfg.maxRetries < 0 {
		return nil, configErr("maxRetries must be zero or greater")
	}
	if cfg.timeout < 0 {
		return nil, configErr("timeout must be zero or greater")
	}
	httpClient := cfg.httpClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: cfg.timeout, CheckRedirect: dropKeyOnCrossHostRedirect}
	}
	c := &Client{
		apiKey:     apiKey,
		baseURL:    cfg.baseURL,
		http:       httpClient,
		maxRetries: cfg.maxRetries,
		retryBase:  cfg.retryBase,
		ownsHTTP:   cfg.httpClient == nil,
	}
	c.IpGeolocation = &IpGeolocationAPI{c: c}
	c.NetworkEngineering = &NetworkEngineeringAPI{c: c}
	c.Verification = &VerificationAPI{c: c}
	c.ReverseGeocoding = &ReverseGeocodingAPI{c: c}
	return c, nil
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
// created. A transport supplied with WithHTTPClient is not closed; that
// client still owns it.
func (c *Client) Close() {
	if c == nil || !c.ownsHTTP || c.http == nil {
		return
	}
	c.http.CloseIdleConnections()
}

// Request performs a GET for a path under /data/ and returns the raw JSON.
// Optional params are sent as given. The API key is attached as a header.
// Paths outside /data/ are rejected before any request.
func (c *Client) Request(ctx context.Context, endpointPath string, params map[string]string) (json.RawMessage, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	for k := range params {
		if strings.EqualFold(k, "key") {
			return nil, configErr("the api key is sent in the x-bdc-key header and cannot be passed as a parameter")
		}
	}
	p, err := normaliseDataPath(endpointPath)
	if err != nil {
		return nil, err
	}
	attempts := c.maxRetries + 1
	var last *APIError
	for i := 0; i < attempts; i++ {
		if i > 0 {
			if err := c.pause(ctx, p, i); err != nil {
				return nil, err
			}
		}
		body, status, reqErr := c.once(ctx, p, params)
		if reqErr != nil {
			if ctx.Err() != nil {
				return nil, c.networkErr(p, ctx.Err())
			}
			last = c.networkErr(p, reqErr)
			continue
		}
		if status >= 200 && status < 300 {
			return json.RawMessage(body), nil
		}
		apiErr := c.httpErr(status, p, body)
		if retryableStatus(status) && i < attempts-1 {
			last = apiErr
			continue
		}
		return nil, apiErr
	}
	if last == nil {
		last = c.networkErr(p, errString("request failed"))
	}
	return nil, last
}

func (c *Client) get(ctx context.Context, endpointPath string, params query, dest any) error {
	var raw map[string]string
	if params != nil {
		raw = map[string]string(params)
	}
	body, err := c.Request(ctx, endpointPath, raw)
	if err != nil {
		return err
	}
	if dest == nil {
		return nil
	}
	if err := json.Unmarshal(body, dest); err != nil {
		// A malformed or non-JSON body is a server failure. It is not an
		// invalid request, and it is always an *APIError.
		return &APIError{
			Kind:        KindServer,
			Endpoint:    endpointPath,
			Description: c.redact("could not decode the response: " + err.Error()),
			cause:       err,
		}
	}
	return nil
}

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
	req.Header.Set(apiKeyHeader, c.apiKey)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

func (c *Client) pause(ctx context.Context, endpointPath string, attempt int) error {
	base := c.retryBase
	if base <= 0 {
		base = time.Millisecond
	}
	d := base << (attempt - 1)
	jitter := time.Duration(rand.Int63n(int64(d/2) + 1))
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

func (c *Client) redact(s string) string {
	if c == nil || c.apiKey == "" || s == "" || !strings.Contains(s, c.apiKey) {
		return s
	}
	repl := "****"
	if len(c.apiKey) > 4 {
		repl = c.apiKey[:4] + "…"
	}
	return strings.ReplaceAll(s, c.apiKey, repl)
}

func dropKeyOnCrossHostRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errString("bigdatacloud: stopped after 10 redirects")
	}
	if len(via) > 0 && !sameHost(req.URL, via[0].URL) {
		req.Header.Del(apiKeyHeader)
	}
	return nil
}

func sameHost(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	return strings.EqualFold(a.Host, b.Host)
}

func normaliseDataPath(endpointPath string) (string, error) {
	endpointPath = strings.TrimSpace(endpointPath)
	if endpointPath == "" {
		return "", configErr("path must not be empty")
	}
	if strings.Contains(endpointPath, "://") || strings.ContainsAny(endpointPath, "?#\\") {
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
