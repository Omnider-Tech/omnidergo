package omnider

import (
	"context"
	"net/url"
)

// Appointments mirrors /appointments routes.
type Appointments struct {
	http *HTTPClient
}

// Availability is GET /appointments/availability.
func (a *Appointments) Availability(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	if v, ok := params["date"]; ok && v != nil {
		query["date"] = v
	}
	return a.http.Get(ctx, "/appointments/availability", query)
}

// Create is POST /appointments.
func (a *Appointments) Create(ctx context.Context, body any) (map[string]any, error) {
	return a.http.Post(ctx, "/appointments", body)
}

// Retrieve is GET /appointments/:id.
func (a *Appointments) Retrieve(ctx context.Context, id string) (map[string]any, error) {
	return a.http.Get(ctx, "/appointments/"+url.PathEscape(id), nil)
}

// Cancel is PATCH /appointments/:id. Defaults body to status=cancelled when body is nil.
func (a *Appointments) Cancel(ctx context.Context, id string, body any) (map[string]any, error) {
	if body == nil {
		body = map[string]any{"status": "cancelled"}
	}
	return a.http.Patch(ctx, "/appointments/"+url.PathEscape(id), body)
}
