package omnider

import (
	"context"
	"net/url"
)

// Messages mirrors /messages routes.
type Messages struct {
	http *HTTPClient
}

// Status is GET /messages/:id/status.
func (m *Messages) Status(ctx context.Context, id string) (map[string]any, error) {
	return m.http.Get(ctx, "/messages/"+url.PathEscape(id)+"/status", nil)
}
