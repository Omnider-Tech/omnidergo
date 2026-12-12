package omnider

import (
	"context"
	"net/url"
)

// Contacts mirrors omniderrest /contacts routes.
type Contacts struct {
	http *HTTPClient
}

// List is GET /contacts.
func (c *Contacts) List(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"page", "search", "channel_id", "platform"} {
		if v, ok := params[key]; ok && v != nil {
			query[key] = v
		}
	}
	return c.http.Get(ctx, "/contacts", query)
}

// Find is GET /contacts/find.
func (c *Contacts) Find(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"phone", "whatsapp", "email"} {
		if v, ok := params[key]; ok && v != nil {
			query[key] = v
		}
	}
	return c.http.Get(ctx, "/contacts/find", query)
}

// Retrieve is GET /contacts/:id.
func (c *Contacts) Retrieve(ctx context.Context, id string) (map[string]any, error) {
	return c.http.Get(ctx, "/contacts/"+url.PathEscape(id), nil)
}

// Create is POST /contacts.
func (c *Contacts) Create(ctx context.Context, body map[string]any) (map[string]any, error) {
	return c.http.Post(ctx, "/contacts", body)
}

// Capture is POST /contacts/capture.
func (c *Contacts) Capture(ctx context.Context, body map[string]any) (map[string]any, error) {
	return c.http.Post(ctx, "/contacts/capture", body)
}

// Update is PUT /contacts/:id.
func (c *Contacts) Update(ctx context.Context, id string, body map[string]any) (map[string]any, error) {
	return c.http.Put(ctx, "/contacts/"+url.PathEscape(id), body)
}

// Upsert is PUT /contacts/update.
func (c *Contacts) Upsert(ctx context.Context, body map[string]any) (map[string]any, error) {
	return c.http.Put(ctx, "/contacts/update", body)
}
