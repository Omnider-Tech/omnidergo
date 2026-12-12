package omnider

import "context"

// Labels mirrors GET /labels.
type Labels struct {
	http *HTTPClient
}

// List is GET /labels.
func (l *Labels) List(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	if v, ok := params["page"]; ok && v != nil {
		query["page"] = v
	}
	return l.http.Get(ctx, "/labels", query)
}