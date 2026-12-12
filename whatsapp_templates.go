package omnider

import (
	"context"
	"net/url"
)

// WhatsappTemplates mirrors GET /whatsapp-templates.
type WhatsappTemplates struct {
	http *HTTPClient
}

// List is GET /whatsapp-templates.
func (w *WhatsappTemplates) List(ctx context.Context, params map[string]any) (map[string]any, error) {
	query := map[string]any{}
	for _, key := range []string{"channel_id", "page", "search", "language", "meta_status", "local_status"} {
		if v, ok := params[key]; ok && v != nil {
			query[key] = v
		}
	}
	return w.http.Get(ctx, "/whatsapp-templates", query)
}

// Retrieve is GET /whatsapp-templates/:id.
func (w *WhatsappTemplates) Retrieve(ctx context.Context, id string) (map[string]any, error) {
	return w.http.Get(ctx, "/whatsapp-templates/"+url.PathEscape(id), nil)
}