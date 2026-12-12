package omnider

import (
	"context"
	"fmt"
	"net/url"
)

// Emails mirrors /emails routes.
type Emails struct {
	http *HTTPClient
}

// List is GET /emails.
func (e *Emails) List(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"page", "channel_id", "contact_id", "status", "search", "platform"} {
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
	return e.http.Get(ctx, "/emails", query)
}

// Find is GET /emails/find.
func (e *Emails) Find(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"contact_id", "email", "channel_id"} {
		if v, ok := params[key]; ok && v != nil {
			query[key] = v
		}
	}
	return e.http.Get(ctx, "/emails/find", query)
}

// Messages is GET /emails/:id/messages.
func (e *Emails) Messages(ctx context.Context, id string, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	if v, ok := params["page"]; ok && v != nil {
		query["page"] = v
	}
	return e.http.Get(ctx, "/emails/"+url.PathEscape(id)+"/messages", query)
}

// Send is POST /emails/send.
func (e *Emails) Send(ctx context.Context, body any) (map[string]any, error) {
	return e.http.Post(ctx, "/emails/send", body)
}

// Reply is POST /emails/:conversationId/reply.
func (e *Emails) Reply(ctx context.Context, conversationID string, body any) (map[string]any, error) {
	return e.http.Post(ctx, "/emails/"+url.PathEscape(conversationID)+"/reply", body)
}

// Status is GET /emails/:id/status.
func (e *Emails) Status(ctx context.Context, id string) (map[string]any, error) {
	return e.http.Get(ctx, "/emails/"+url.PathEscape(id)+"/status", nil)
}
