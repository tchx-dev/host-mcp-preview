package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
)

func TestOIDC(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var issuer string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			json.NewEncoder(w).Encode(map[string]any{"issuer": issuer, "jwks_uri": issuer + "/keys", "id_token_signing_alg_values_supported": []string{"RS256"}})
		case "/keys":
			json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "test", Algorithm: "RS256", Use: "sig"}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	issuer = server.URL
	c := Config{Mode: "oauth", Issuer: issuer, Resource: "https://host.example/mcp", ClientID: "host-client", Scopes: []string{"host:access"}}
	p, err := newWithClient(context.Background(), c, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	sign := func(changes map[string]any, k *rsa.PrivateKey) string {
		t.Helper()
		claims := map[string]any{"iss": issuer, "aud": c.Resource, "azp": c.ClientID, "sub": "user", "typ": "Bearer", "scope": "host:access", "exp": time.Now().Add(time.Hour).Unix()}
		for k, v := range changes {
			claims[k] = v
		}
		b, _ := json.Marshal(claims)
		signer, e := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: k}, (&jose.SignerOptions{}).WithHeader("kid", "test"))
		if e != nil {
			t.Fatal(e)
		}
		obj, e := signer.Sign(b)
		if e != nil {
			t.Fatal(e)
		}
		raw, e := obj.CompactSerialize()
		if e != nil {
			t.Fatal(e)
		}
		return raw
	}
	handler := p.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if info := mcpauth.TokenInfoFromContext(r.Context()); info == nil || info.UserID != "user" {
			t.Error("missing identity")
		}
		w.WriteHeader(204)
	}))
	for _, tc := range []struct {
		name, token string
		status      int
	}{
		{"valid", sign(nil, key), 204},
		{"missing", "", 401},
		{"malformed", "bad", 401},
		{"signature", sign(nil, other), 401},
		{"issuer", sign(map[string]any{"iss": "https://wrong.example"}, key), 401},
		{"audience", sign(map[string]any{"aud": "https://odoo.example/mcp"}, key), 401},
		{"expired", sign(map[string]any{"exp": time.Now().Add(-time.Hour).Unix()}, key), 401},
		{"missing expiry", sign(map[string]any{"exp": nil}, key), 401},
		{"future", sign(map[string]any{"nbf": time.Now().Add(time.Hour).Unix()}, key), 401},
		{"id token", sign(map[string]any{"typ": "ID"}, key), 401},
		{"missing subject", sign(map[string]any{"sub": ""}, key), 401},
		{"wrong azp", sign(map[string]any{"azp": "other-client"}, key), 401},
		{"missing azp", sign(map[string]any{"azp": nil}, key), 401},
		{"empty azp", sign(map[string]any{"azp": ""}, key), 401},
		{"invalid azp type", sign(map[string]any{"azp": []string{c.ClientID}}, key), 401},
		{"scope", sign(map[string]any{"scope": "other"}, key), 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/mcp", nil)
			if tc.token != "" {
				r.Header.Set("Authorization", "Bearer "+tc.token)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("got %d want %d: %s", w.Code, tc.status, w.Body.String())
			}
			if tc.status >= 400 && !strings.Contains(w.Header().Get("WWW-Authenticate"), "https://host.example/.well-known/oauth-protected-resource/mcp") {
				t.Fatal("missing discovery challenge")
			}
		})
	}
	w := httptest.NewRecorder()
	p.Metadata.ServeHTTP(w, httptest.NewRequest("GET", "/.well-known/oauth-protected-resource/mcp", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), issuer) || !strings.Contains(w.Body.String(), c.Resource) {
		t.Fatal(w.Body.String())
	}
}
