package omnider

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"strings"
)

const verifierAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~"

// AuthorizationURLParams builds GET /oauth/authorize.
type AuthorizationURLParams struct {
	ClientID     string
	RedirectURI  string
	Scope        string
	Scopes       []string
	State        string
	CodeVerifier string
}

// AuthorizationURLResult is authorize URL + PKCE material.
type AuthorizationURLResult struct {
	URL           string
	State         string
	CodeVerifier  string
	CodeChallenge string
}

// ExchangeCodeParams is POST /oauth/token (authorization_code).
type ExchangeCodeParams struct {
	Code         string
	RedirectURI  string
	ClientID     string
	CodeVerifier string
}

// RefreshParams is POST /oauth/token (refresh_token).
type RefreshParams struct {
	RefreshToken string
	ClientID     string
}

// OAuth implements OAuth 2.1 Authorization Code + PKCE (S256).
type OAuth struct {
	http *HTTPClient
}

func randomURLSafe(length int) (string, error) {
	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, length)
	for i := 0; i < length; i++ {
		out[i] = verifierAlphabet[int(buf[i])%len(verifierAlphabet)]
	}
	return string(out), nil
}

func codeChallengeS256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func assertValidCodeVerifier(verifier string) error {
	if len(verifier) < 43 || len(verifier) > 128 {
		return &Error{Message: "code_verifier must be 43–128 characters from [A-Za-z0-9-._~]."}
	}
	for _, r := range verifier {
		if !strings.ContainsRune(verifierAlphabet, r) {
			return &Error{Message: "code_verifier must be 43–128 characters from [A-Za-z0-9-._~]."}
		}
	}
	return nil
}

func normalizeScope(scope string, scopes []string) string {
	if len(scopes) > 0 {
		parts := make([]string, 0, len(scopes))
		for _, item := range scopes {
			item = strings.TrimSpace(item)
			if item != "" {
				parts = append(parts, item)
			}
		}
		return strings.Join(parts, " ")
	}
	return strings.TrimSpace(scope)
}

// CreateAuthorizationURL builds the authorize link and PKCE values.
func (o *OAuth) CreateAuthorizationURL(params AuthorizationURLParams) (AuthorizationURLResult, error) {
	clientID := strings.TrimSpace(params.ClientID)
	redirectURI := strings.TrimSpace(params.RedirectURI)
	if clientID == "" {
		return AuthorizationURLResult{}, &Error{Message: "client_id is required."}
	}
	if redirectURI == "" {
		return AuthorizationURLResult{}, &Error{Message: "redirect_uri is required."}
	}

	state := strings.TrimSpace(params.State)
	if state == "" {
		s, err := randomURLSafe(32)
		if err != nil {
			return AuthorizationURLResult{}, &Error{Message: err.Error()}
		}
		state = s
	}

	verifier := strings.TrimSpace(params.CodeVerifier)
	if verifier == "" {
		v, err := randomURLSafe(64)
		if err != nil {
			return AuthorizationURLResult{}, &Error{Message: err.Error()}
		}
		verifier = v
	}
	if err := assertValidCodeVerifier(verifier); err != nil {
		return AuthorizationURLResult{}, err
	}
	challenge := codeChallengeS256(verifier)

	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("state", state)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	scope := normalizeScope(params.Scope, params.Scopes)
	if scope != "" {
		q.Set("scope", scope)
	}

	authURL := strings.TrimRight(o.http.BaseURI, "/") + "/oauth/authorize?" + q.Encode()
	return AuthorizationURLResult{
		URL:           authURL,
		State:         state,
		CodeVerifier:  verifier,
		CodeChallenge: challenge,
	}, nil
}

// ExchangeCode POST /oauth/token (authorization_code).
func (o *OAuth) ExchangeCode(ctx context.Context, params ExchangeCodeParams) (map[string]any, error) {
	code := strings.TrimSpace(params.Code)
	redirectURI := strings.TrimSpace(params.RedirectURI)
	clientID := strings.TrimSpace(params.ClientID)
	verifier := params.CodeVerifier
	if code == "" || redirectURI == "" || clientID == "" || verifier == "" {
		return nil, &Error{Message: "code, redirect_uri, client_id, and code_verifier are required."}
	}
	return o.http.PostPublic(ctx, "/oauth/token", map[string]any{
		"grant_type":    "authorization_code",
		"code":          code,
		"redirect_uri":  redirectURI,
		"client_id":     clientID,
		"code_verifier": verifier,
	})
}

// Refresh POST /oauth/token (refresh_token).
func (o *OAuth) Refresh(ctx context.Context, params RefreshParams) (map[string]any, error) {
	refreshToken := strings.TrimSpace(params.RefreshToken)
	clientID := strings.TrimSpace(params.ClientID)
	if refreshToken == "" || clientID == "" {
		return nil, &Error{Message: "refresh_token and client_id are required."}
	}
	return o.http.PostPublic(ctx, "/oauth/token", map[string]any{
		"grant_type":    "refresh_token",
		"refresh_token": refreshToken,
		"client_id":     clientID,
	})
}

// CodeChallengeS256 exports PKCE challenge for tests.
func CodeChallengeS256(verifier string) string {
	return codeChallengeS256(verifier)
}