package omnider

import "testing"

func TestNewClient(t *testing.T) {
	c, err := NewClient("od_test_key")
	if err != nil {
		t.Fatal(err)
	}
	if c.APIKey != "od_test_key" {
		t.Fatalf("api key = %q", c.APIKey)
	}
	if c.BaseURI != DefaultBaseURI {
		t.Fatalf("base uri = %q", c.BaseURI)
	}
	if c.Contacts == nil {
		t.Fatal("contacts is nil")
	}
	if c.OAuth == nil {
		t.Fatal("oauth is nil")
	}
	if c.Labels == nil || c.Departments == nil || c.Agents == nil ||
		c.Templates == nil || c.WhatsappTemplates == nil {
		t.Fatal("catalog resources are nil")
	}
}

func TestNewClientEmptyKey(t *testing.T) {
	c, err := NewClient("")
	if err != nil {
		t.Fatal(err)
	}
	if c.APIKey != "" {
		t.Fatalf("api key = %q", c.APIKey)
	}
	if c.OAuth == nil {
		t.Fatal("oauth is nil")
	}
}
