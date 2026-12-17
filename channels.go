package omnider

import (
	"context"
	"fmt"
	"net/url"
)

// Channels mirrors /channels routes.
type Channels struct {
	http *HTTPClient
}

// List is GET /channels.
func (c *Channels) List(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"page", "platform"} {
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
	return c.http.Get(ctx, "/channels", query)
}

// Connection is GET /channels/:id/connection.
func (c *Channels) Connection(ctx context.Context, id string) (map[string]any, error) {
	return c.http.Get(ctx, "/channels/"+url.PathEscape(id)+"/connection", nil)
}

// Ai is GET /channels/:id/ai.
func (c *Channels) Ai(ctx context.Context, id string) (map[string]any, error) {
	return c.http.Get(ctx, channelAiPath(id), nil)
}

// UpdateAi is PATCH /channels/:id/ai. Body may include any subset of the AI sections.
func (c *Channels) UpdateAi(ctx context.Context, id string, body map[string]any) (map[string]any, error) {
	return c.http.Patch(ctx, channelAiPath(id), body)
}

// Persona is GET /channels/:id/ai/persona.
func (c *Channels) Persona(ctx context.Context, id string) (map[string]any, error) {
	return c.http.Get(ctx, channelPersonaPath(id), nil)
}

// UpdatePersona is PATCH /channels/:id/ai/persona. Body is the persona fields, unwrapped.
func (c *Channels) UpdatePersona(ctx context.Context, id string, body map[string]any) (map[string]any, error) {
	return c.http.Patch(ctx, channelPersonaPath(id), body)
}

// AutoLabel is GET /channels/:id/ai/auto-label.
func (c *Channels) AutoLabel(ctx context.Context, id string) (map[string]any, error) {
	return c.http.Get(ctx, channelAutoLabelPath(id), nil)
}

// UpdateAutoLabel is PATCH /channels/:id/ai/auto-label. Body is enabled and on_transfer, unwrapped.
func (c *Channels) UpdateAutoLabel(ctx context.Context, id string, body map[string]any) (map[string]any, error) {
	return c.http.Patch(ctx, channelAutoLabelPath(id), body)
}

// SessionReminder is GET /channels/:id/ai/session-reminder.
func (c *Channels) SessionReminder(ctx context.Context, id string) (map[string]any, error) {
	return c.http.Get(ctx, channelSessionReminderPath(id), nil)
}

// UpdateSessionReminder is PATCH /channels/:id/ai/session-reminder. Body is the gap and reminder fields, unwrapped.
func (c *Channels) UpdateSessionReminder(ctx context.Context, id string, body map[string]any) (map[string]any, error) {
	return c.http.Patch(ctx, channelSessionReminderPath(id), body)
}

func channelAiPath(id string) string {
	return "/channels/" + url.PathEscape(id) + "/ai"
}

func channelPersonaPath(id string) string {
	return channelAiPath(id) + "/persona"
}

func channelAutoLabelPath(id string) string {
	return channelAiPath(id) + "/auto-label"
}

func channelSessionReminderPath(id string) string {
	return channelAiPath(id) + "/session-reminder"
}
