package omnider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func catalogTestClient(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := NewClient("od_test", WithBaseURI(srv.URL), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}
	return c, srv
}

func okListJSON() []byte {
	b, _ := json.Marshal(map[string]any{
		"success": true,
		"data":    []any{map[string]any{"id": "x1", "name": "A"}},
		"meta":    map[string]any{"total": 1, "page": 1, "limit": 500, "pages": 1},
	})
	return b
}

func TestLabelsList(t *testing.T) {
	var lastPath, lastQuery string
	c, _ := catalogTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		lastPath = r.URL.Path
		lastQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(okListJSON())
	})
	ctx := context.Background()
	res, err := c.Labels.List(ctx, map[string]any{"page": 2})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := res["data"].([]any)
	if len(data) == 0 {
		t.Fatal("expected data")
	}
	row, _ := data[0].(map[string]any)
	if row["id"] != "x1" {
		t.Fatalf("id = %v", row["id"])
	}
	if lastPath != "/labels" {
		t.Fatalf("path = %q", lastPath)
	}
	q, _ := url.ParseQuery(lastQuery)
	if q.Get("page") != "2" {
		t.Fatalf("page = %q", q.Get("page"))
	}
}

func TestDepartmentsList(t *testing.T) {
	var lastPath string
	c, _ := catalogTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		lastPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(okListJSON())
	})
	_, err := c.Departments.List(context.Background(), map[string]any{"page": 1})
	if err != nil {
		t.Fatal(err)
	}
	if lastPath != "/departments" {
		t.Fatalf("path = %q", lastPath)
	}
}

func TestAgentsListWithDepartment(t *testing.T) {
	var lastQuery string
	c, _ := catalogTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		lastQuery = r.URL.RawQuery
		if r.URL.Path != "/agents" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(okListJSON())
	})
	_, err := c.Agents.List(context.Background(), map[string]any{
		"page":          1,
		"department_id": "dep1",
	})
	if err != nil {
		t.Fatal(err)
	}
	q, _ := url.ParseQuery(lastQuery)
	if q.Get("department_id") != "dep1" {
		t.Fatalf("department_id = %q", q.Get("department_id"))
	}
}

func TestTemplatesListAndRetrieve(t *testing.T) {
	call := 0
	c, _ := catalogTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		call++
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/templates" && r.Method == http.MethodGet:
			q, _ := url.ParseQuery(r.URL.RawQuery)
			if q.Get("search") != "siparis" || q.Get("message_type") != "text" ||
				q.Get("is_active") != "true" || q.Get("tag") != "order" {
				t.Errorf("query = %q", r.URL.RawQuery)
			}
			_, _ = w.Write(okListJSON())
		case r.URL.Path == "/templates/t1":
			b, _ := json.Marshal(map[string]any{
				"success": true,
				"data":    map[string]any{"id": "t1", "title": "Hi"},
			})
			_, _ = w.Write(b)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
	})
	ctx := context.Background()
	_, err := c.Templates.List(ctx, map[string]any{
		"page":         1,
		"search":       "siparis",
		"message_type": "text",
		"is_active":    true,
		"tag":          "order",
	})
	if err != nil {
		t.Fatal(err)
	}
	detail, err := c.Templates.Retrieve(ctx, "t1")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := detail["data"].(map[string]any)
	if data["id"] != "t1" {
		t.Fatalf("id = %v", data["id"])
	}
	if call != 2 {
		t.Fatalf("calls = %d", call)
	}
}

func TestWhatsappTemplatesListAndRetrieve(t *testing.T) {
	paths := []string{}
	c, _ := catalogTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/whatsapp-templates":
			q, _ := url.ParseQuery(r.URL.RawQuery)
			for key, want := range map[string]string{
				"channel_id":   "ch_wa",
				"search":       "siparis",
				"language":     "tr",
				"meta_status":  "APPROVED",
				"local_status": "SUBMITTED",
			} {
				if q.Get(key) != want {
					t.Errorf("%s = %q want %q", key, q.Get(key), want)
				}
			}
			_, _ = w.Write(okListJSON())
		case "/whatsapp-templates/wt1":
			b, _ := json.Marshal(map[string]any{
				"success": true,
				"data":    map[string]any{"id": "wt1", "name": "order"},
			})
			_, _ = w.Write(b)
		default:
			t.Errorf("path %q", r.URL.Path)
		}
	})
	ctx := context.Background()
	_, err := c.WhatsappTemplates.List(ctx, map[string]any{
		"channel_id":   "ch_wa",
		"page":         1,
		"search":       "siparis",
		"language":     "tr",
		"meta_status":  "APPROVED",
		"local_status": "SUBMITTED",
	})
	if err != nil {
		t.Fatal(err)
	}
	detail, err := c.WhatsappTemplates.Retrieve(ctx, "wt1")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := detail["data"].(map[string]any)
	if data["id"] != "wt1" {
		t.Fatalf("id = %v", data["id"])
	}
	if len(paths) != 2 || !strings.HasSuffix(paths[0], "/whatsapp-templates") {
		t.Fatalf("paths = %v", paths)
	}
}