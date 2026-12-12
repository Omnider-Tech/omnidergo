package omnider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// HTTPClient performs authenticated JSON requests against the Omnider REST API.
type HTTPClient struct {
	BaseURI    string
	APIKey     string
	HTTPClient *http.Client
}

func newHTTPClient(baseURI, apiKey string, timeout time.Duration, hc *http.Client) *HTTPClient {
	if hc == nil {
		hc = &http.Client{Timeout: timeout}
	}
	return &HTTPClient{
		BaseURI:    strings.TrimRight(baseURI, "/"),
		APIKey:     apiKey,
		HTTPClient: hc,
	}
}

func buildQuery(query map[string]any) string {
	if len(query) == 0 {
		return ""
	}
	vals := url.Values{}
	for key, value := range query {
		if value == nil {
			continue
		}
		switch v := value.(type) {
		case []string:
			for _, item := range v {
				vals.Add(key, item)
			}
		case []any:
			for _, item := range v {
				if item == nil {
					continue
				}
				vals.Add(key, fmt.Sprint(item))
			}
		default:
			vals.Set(key, fmt.Sprint(v))
		}
	}
	return vals.Encode()
}

func (c *HTTPClient) request(ctx context.Context, method, path string, query map[string]any, body any, public bool) (map[string]any, error) {
	u, err := url.Parse(c.BaseURI + "/" + strings.TrimLeft(path, "/"))
	if err != nil {
		return nil, &Error{Message: err.Error()}
	}
	if qs := buildQuery(query); qs != "" {
		u.RawQuery = qs
	}

	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, &Error{Message: err.Error()}
		}
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), reader)
	if err != nil {
		return nil, &Error{Message: err.Error()}
	}
	req.Header.Set("Accept", "application/json")
	if !public && c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
		req.Header.Set("X-API-Token", c.APIKey)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, &Error{Message: err.Error()}
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, &Error{Message: err.Error()}
	}

	var parsed any
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &parsed); err != nil {
			parsed = string(raw)
		}
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		msg := fmt.Sprintf("omnider: API request failed with status %d", res.StatusCode)
		if m, ok := parsed.(map[string]any); ok {
			if e, ok := m["error"].(string); ok && e != "" {
				msg = e
			} else if e, ok := m["message"].(string); ok && e != "" {
				msg = e
			}
		}
		return nil, &APIError{StatusCode: res.StatusCode, Body: parsed, Message: msg}
	}

	if parsed == nil {
		return map[string]any{}, nil
	}
	if s, ok := parsed.(string); ok {
		return map[string]any{"raw": s}, nil
	}
	if m, ok := parsed.(map[string]any); ok {
		return m, nil
	}
	return map[string]any{"data": parsed}, nil
}

func (c *HTTPClient) Get(ctx context.Context, path string, query map[string]any) (map[string]any, error) {
	return c.request(ctx, http.MethodGet, path, query, nil, false)
}

func (c *HTTPClient) Post(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.request(ctx, http.MethodPost, path, nil, body, false)
}

// PostPublic POSTs without Authorization / X-API-Token (OAuth token endpoint).
func (c *HTTPClient) PostPublic(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.request(ctx, http.MethodPost, path, nil, body, true)
}

func (c *HTTPClient) Put(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.request(ctx, http.MethodPut, path, nil, body, false)
}

func (c *HTTPClient) Patch(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.request(ctx, http.MethodPatch, path, nil, body, false)
}

func (c *HTTPClient) Delete(ctx context.Context, path string, query map[string]any) (map[string]any, error) {
	return c.request(ctx, http.MethodDelete, path, query, nil, false)
}
