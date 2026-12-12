package omnider

import (
	"context"
	"fmt"
	"net/url"
)

// Conversations mirrors /conversations routes.
type Conversations struct {
	http *HTTPClient
}

// List is GET /conversations.
func (c *Conversations) List(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"page", "channel_id", "contact_id", "platform", "status", "search"} {
		if v, ok := params[key]; ok && v != nil {
			query[key] = v
		}
	}
	if v, ok := params["unread"]; ok && v != nil {
		switch unread := v.(type) {
		case bool:
			if unread {
				query["unread"] = "true"
			} else {
				query["unread"] = "false"
			}
		default:
			query["unread"] = fmt.Sprint(v)
		}
	}
	return c.http.Get(ctx, "/conversations", query)
}

// Find is GET /conversations/find.
func (c *Conversations) Find(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"contact_id", "phone", "channel_id"} {
		if v, ok := params[key]; ok && v != nil {
			query[key] = v
		}
	}
	return c.http.Get(ctx, "/conversations/find", query)
}

// Messages is GET /conversations/:id/messages.
func (c *Conversations) Messages(ctx context.Context, id string, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	if v, ok := params["page"]; ok && v != nil {
		query["page"] = v
	}
	return c.http.Get(ctx, "/conversations/"+url.PathEscape(id)+"/messages", query)
}

// Send is POST /conversations/send.
func (c *Conversations) Send(ctx context.Context, body any) (map[string]any, error) {
	return c.http.Post(ctx, "/conversations/send", body)
}

// Assign is PATCH /conversations/:id/assign.
func (c *Conversations) Assign(ctx context.Context, id string, body any) (map[string]any, error) {
	return c.http.Patch(ctx, "/conversations/"+url.PathEscape(id)+"/assign", body)
}

// Close is PATCH /conversations/:id/close.
func (c *Conversations) Close(ctx context.Context, id string) (map[string]any, error) {
	return c.http.Patch(ctx, "/conversations/"+url.PathEscape(id)+"/close", nil)
}

// Reopen is PATCH /conversations/:id/reopen.
func (c *Conversations) Reopen(ctx context.Context, id string) (map[string]any, error) {
	return c.http.Patch(ctx, "/conversations/"+url.PathEscape(id)+"/reopen", nil)
}

// AddLabel is PUT /conversations/:id/labels/:labelId.
func (c *Conversations) AddLabel(ctx context.Context, id, labelID string) (map[string]any, error) {
	return c.http.Put(ctx, "/conversations/"+url.PathEscape(id)+"/labels/"+url.PathEscape(labelID), nil)
}

// RemoveLabel is DELETE /conversations/:id/labels/:labelId.
func (c *Conversations) RemoveLabel(ctx context.Context, id, labelID string) (map[string]any, error) {
	return c.http.Delete(ctx, "/conversations/"+url.PathEscape(id)+"/labels/"+url.PathEscape(labelID), nil)
}
