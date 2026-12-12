package omnider

import "context"

// Agents mirrors GET /agents.
type Agents struct {
	http *HTTPClient
}

// List is GET /agents.
func (a *Agents) List(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"page", "department_id"} {
		if v, ok := params[key]; ok && v != nil {
			query[key] = v
		}
	}
	return a.http.Get(ctx, "/agents", query)
}