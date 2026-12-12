package omnider

import (
	"context"
	"fmt"
)

// Campaigns mirrors GET /campaigns.
type Campaigns struct {
	http *HTTPClient
}

// List is GET /campaigns.
func (c *Campaigns) List(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"page", "search", "channel_id", "status"} {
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
	return c.http.Get(ctx, "/campaigns", query)
}
