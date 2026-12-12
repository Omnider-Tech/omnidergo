package omnider

import (
	"context"
	"net/url"
)

// Calls mirrors /calls routes.
type Calls struct {
	http *HTTPClient
}

// List is GET /calls.
func (c *Calls) List(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"page", "limit", "channel_id", "direction", "status", "from", "to"} {
		if v, ok := params[key]; ok && v != nil {
			query[key] = v
		}
	}
	return c.http.Get(ctx, "/calls", query)
}

// Retrieve is GET /calls/:id.
func (c *Calls) Retrieve(ctx context.Context, id string) (map[string]any, error) {
	return c.http.Get(ctx, "/calls/"+url.PathEscape(id), nil)
}

// Dial is POST /calls/dial.
func (c *Calls) Dial(ctx context.Context, body any) (map[string]any, error) {
	return c.http.Post(ctx, "/calls/dial", body)
}
