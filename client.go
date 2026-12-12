package omnider

import (
	"net/http"
	"time"
)

// DefaultBaseURI is the production Omnider REST API base URL.
const DefaultBaseURI = "https://rest.omnider.com"

// Client is the Omnider REST API client.
type Client struct {
	APIKey            string
	BaseURI           string
	Contacts          *Contacts
	OAuth             *OAuth
	Labels            *Labels
	Departments       *Departments
	Agents            *Agents
	Templates         *Templates
	WhatsappTemplates *WhatsappTemplates
	Campaigns         *Campaigns
	Channels          *Channels
	Appointments      *Appointments
	Calls             *Calls
	Messages          *Messages
	Emails            *Emails
	Conversations     *Conversations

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

// NewClient creates a client. Empty apiKey is allowed for OAuth bootstrap.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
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
	c.OAuth = &OAuth{http: httpClient}
	c.Labels = &Labels{http: httpClient}
	c.Departments = &Departments{http: httpClient}
	c.Agents = &Agents{http: httpClient}
	c.Templates = &Templates{http: httpClient}
	c.WhatsappTemplates = &WhatsappTemplates{http: httpClient}
	c.Campaigns = &Campaigns{http: httpClient}
	c.Channels = &Channels{http: httpClient}
	c.Appointments = &Appointments{http: httpClient}
	c.Calls = &Calls{http: httpClient}
	c.Messages = &Messages{http: httpClient}
	c.Emails = &Emails{http: httpClient}
	c.Conversations = &Conversations{http: httpClient}
	return c, nil
}

func trimRightSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}
