package omnider

import "context"

// Departments mirrors GET /departments.
type Departments struct {
	http *HTTPClient
}

// List is GET /departments.
func (d *Departments) List(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	if v, ok := params["page"]; ok && v != nil {
		query["page"] = v
	}
	return d.http.Get(ctx, "/departments", query)
}