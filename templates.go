package omnider

import (
	"context"
	"fmt"
	"net/url"
)

// Templates mirrors GET /templates.
type Templates struct {
	http *HTTPClient
}

// List is GET /templates.
func (t *Templates) List(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"page", "search", "message_type", "tag"} {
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
	return t.http.Get(ctx, "/templates", query)
}

// Retrieve is GET /templates/:id.
func (t *Templates) Retrieve(ctx context.Context, id string) (map[string]any, error) {
	return t.http.Get(ctx, "/templates/"+url.PathEscape(id), nil)
}