package omnider

import (
	"net/http"
	"time"
)

// DefaultBaseURI is the production Omnider REST API base URL.
const DefaultBaseURI = "https://rest.omnider.com"

// Client is the Omnider REST API client.
type Client struct {
	APIKey   string
	BaseURI  string
	Contacts *Contacts

	http *HTTPClient
}

// Option configures Client.
type Option func(*clientOptions)

type clientOptions struct {
	baseURI    string
	timeout    time.Duration
	httpClient *http.Client
}

// WithBaseURI overrides the API base URL.
func WithBaseURI(baseURI string) Option {
	return func(o *clientOptions) {
		o.baseURI = baseURI
	}
}

// WithTimeout sets the HTTP client timeout.
func WithTimeout(d time.Duration) Option {
	return func(o *clientOptions) {
		o.timeout = d
	}
}

// WithHTTPClient injects a custom http.Client (tests).
func WithHTTPClient(hc *http.Client) Option {
	return func(o *clientOptions) {
		o.httpClient = hc
	}
}

// NewClient creates a client. apiKey must be non-empty.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, &Error{Message: "omnider: API key must not be empty"}
	}
	o := &clientOptions{
		baseURI: DefaultBaseURI,
		timeout: 30 * time.Second,
	}
	for _, opt := range opts {
		opt(o)
	}
	httpClient := newHTTPClient(o.baseURI, apiKey, o.timeout, o.httpClient)
	c := &Client{
		APIKey:  apiKey,
		BaseURI: trimRightSlash(o.baseURI),
		http:    httpClient,
	}
	c.Contacts = &Contacts{http: httpClient}
	return c, nil
}

func trimRightSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}
