package omnider

import (
	"context"
	"fmt"
	"net/url"
)

// Channels mirrors /channels routes.
type Channels struct {
	http *HTTPClient
}

// List is GET /channels.
func (c *Channels) List(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"page", "platform"} {
		if v, ok := params[key]; ok && v != nil {
			query[key] = v
		}
	}
	if v, ok := params["is_active"]; ok && v != nil {
		switch active := v.(type) {
		case bool:
			if active {
				query["is_active"] = "true"
			} else {
				query["is_active"] = "false"
			}
		default:
			query["is_active"] = fmt.Sprint(v)
		}
	}
	return c.http.Get(ctx, "/channels", query)
}

// Connection is GET /channels/:id/connection.
func (c *Channels) Connection(ctx context.Context, id string) (map[string]any, error) {
	return c.http.Get(ctx, "/channels/"+url.PathEscape(id)+"/connection", nil)
}
