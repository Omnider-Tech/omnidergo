package omnider

import (
	"context"
	"os"
	"testing"
)

func TestContactsListIntegration(t *testing.T) {
	loadDotEnv(t)
	token := os.Getenv("OMNIDER_API_TOKEN")
	base := os.Getenv("OMNIDER_BASE_URI")
	if token == "" || base == "" {
		t.Skip("Set OMNIDER_BASE_URI and OMNIDER_API_TOKEN in .env (see .env.example).")
	}

	client, err := NewClient(token, WithBaseURI(base))
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.Contacts.List(context.Background(), map[string]any{"page": 1})
	if err != nil {
		t.Fatal(err)
	}
	success, _ := res["success"].(bool)
	if !success {
		t.Fatalf("success=false: %#v", res)
	}
	if _, ok := res["data"].([]any); !ok {
		t.Fatalf("data not array: %#v", res["data"])
	}
}
