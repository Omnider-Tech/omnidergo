package omnider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const rfc7636Verifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
const rfc7636Challenge = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"

func TestCreateAuthorizationURLPKCE(t *testing.T) {
	c, err := NewClient("", WithBaseURI("https://rest.example.test"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.OAuth.CreateAuthorizationURL(AuthorizationURLParams{
		ClientID:     "omnider-mcp",
		RedirectURI:  "https://app.example.com/oauth/callback",
		Scopes:       []string{"contacts:list", "messages:send"},
		State:        "demo-state",
		CodeVerifier: rfc7636Verifier,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.CodeVerifier != rfc7636Verifier {
		t.Fatalf("verifier = %q", res.CodeVerifier)
	}
	if res.CodeChallenge != rfc7636Challenge {
		t.Fatalf("challenge = %q want %q", res.CodeChallenge, rfc7636Challenge)
	}
	if res.State != "demo-state" {
		t.Fatalf("state = %q", res.State)
	}

	parsed, err := url.Parse(res.URL)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Host != "rest.example.test" {
		t.Fatalf("host = %q", parsed.Host)
	}
	if parsed.Path != "/oauth/authorize" {
		t.Fatalf("path = %q", parsed.Path)
	}
	q := parsed.Query()
	if q.Get("response_type") != "code" {
		t.Fatalf("response_type = %q", q.Get("response_type"))
	}
	if q.Get("client_id") != "omnider-mcp" {
		t.Fatalf("client_id = %q", q.Get("client_id"))
	}
	if q.Get("redirect_uri") != "https://app.example.com/oauth/callback" {
		t.Fatalf("redirect_uri = %q", q.Get("redirect_uri"))
	}
	if q.Get("scope") != "contacts:list messages:send" {
		t.Fatalf("scope = %q", q.Get("scope"))
	}
	if q.Get("code_challenge") != rfc7636Challenge {
		t.Fatalf("code_challenge = %q", q.Get("code_challenge"))
	}
	if q.Get("code_challenge_method") != "S256" {
		t.Fatalf("method = %q", q.Get("code_challenge_method"))
	}
}

func TestCodeChallengeS256RFC7636(t *testing.T) {
	if got := CodeChallengeS256(rfc7636Verifier); got != rfc7636Challenge {
		t.Fatalf("got %q want %q", got, rfc7636Challenge)
	}
}

func TestExchangeCodeWithoutAuthHeaders(t *testing.T) {
	var authHeader, apiToken string
	var body map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")
		apiToken = r.Header.Get("X-API-Token")
		if r.URL.Path != "/oauth/token" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("method = %q", r.Method)
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "access-1",
			"token_type":    "Bearer",
			"expires_in":    3600,
			"refresh_token": "refresh-1",
		})
	}))
	defer srv.Close()

	c, err := NewClient("", WithBaseURI(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.OAuth.ExchangeCode(context.Background(), ExchangeCodeParams{
		Code:         "auth-code",
		RedirectURI:  "https://app.example.com/oauth/callback",
		ClientID:     "omnider-mcp",
		CodeVerifier: rfc7636Verifier,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res["access_token"] != "access-1" {
		t.Fatalf("access_token = %v", res["access_token"])
	}
	if authHeader != "" {
		t.Fatalf("Authorization = %q", authHeader)
	}
	if apiToken != "" {
		t.Fatalf("X-API-Token = %q", apiToken)
	}
	if body["grant_type"] != "authorization_code" {
		t.Fatalf("grant_type = %v", body["grant_type"])
	}
	if body["code"] != "auth-code" {
		t.Fatalf("code = %v", body["code"])
	}
}

func TestRefreshGrant(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "access-2"})
	}))
	defer srv.Close()

	c, _ := NewClient("", WithBaseURI(srv.URL))
	_, err := c.OAuth.Refresh(context.Background(), RefreshParams{
		RefreshToken: "refresh-1",
		ClientID:     "omnider-mcp",
	})
	if err != nil {
		t.Fatal(err)
	}
	if body["grant_type"] != "refresh_token" {
		t.Fatalf("grant_type = %v", body["grant_type"])
	}
	if body["refresh_token"] != "refresh-1" {
		t.Fatalf("refresh_token = %v", body["refresh_token"])
	}
	if body["client_id"] != "omnider-mcp" {
		t.Fatalf("client_id = %v", body["client_id"])
	}
}

func TestCreateAuthorizationURLRequiresClientID(t *testing.T) {
	c, _ := NewClient("", WithBaseURI("https://rest.example.test"))
	_, err := c.OAuth.CreateAuthorizationURL(AuthorizationURLParams{
		ClientID:    "",
		RedirectURI: "https://app.example.com/cb",
	})
	if err == nil || !strings.Contains(err.Error(), "client_id") {
		t.Fatalf("expected client_id error, got %v", err)
	}
}