package auth

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
)

type Config struct {
	Mode, Issuer, Resource, ClientID string
	Scopes                           []string
}

func (c Config) Validate() error {
	if c.Mode == "none" {
		return nil
	}
	if c.Mode != "oauth" {
		return fmt.Errorf("invalid auth mode")
	}
	if strings.TrimSpace(c.ClientID) == "" || strings.TrimSpace(c.ClientID) != c.ClientID {
		return fmt.Errorf("auth client ID is required and must not have surrounding whitespace")
	}
	for _, raw := range []string{c.Issuer, c.Resource} {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			return fmt.Errorf("auth issuer and resource require absolute HTTPS URLs")
		}
	}
	u, _ := url.Parse(c.Resource)
	if u.Path != "/mcp" || u.RawPath != "" {
		return fmt.Errorf("auth resource must end in /mcp")
	}
	return nil
}

type Protection struct {
	Middleware func(http.Handler) http.Handler
	Metadata   http.Handler
}

func New(ctx context.Context, c Config) (*Protection, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if c.Mode == "none" {
		return nil, nil
	}
	client := &http.Client{Timeout: 10 * time.Second}
	return newWithClient(ctx, c, client)
}

func newWithClient(ctx context.Context, c Config, client *http.Client) (*Protection, error) {
	ctx = oidc.ClientContext(ctx, client)
	provider, err := oidc.NewProvider(ctx, c.Issuer)
	if err != nil {
		return nil, fmt.Errorf("OIDC discovery failed")
	}
	verifier := provider.VerifierContext(ctx, &oidc.Config{ClientID: c.Resource, SupportedSigningAlgs: []string{"RS256"}})
	return protection(c, verifier), nil
}

func protection(c Config, verifier *oidc.IDTokenVerifier) *Protection {
	u, _ := url.Parse(c.Resource)
	u.Path = "/.well-known/oauth-protected-resource/mcp"
	verify := func(ctx context.Context, raw string, _ *http.Request) (*mcpauth.TokenInfo, error) {
		token, err := verifier.Verify(ctx, raw)
		if err != nil {
			return nil, mcpauth.ErrInvalidToken
		}
		var claims struct {
			AuthorizedParty string `json:"azp"`
			Type            string `json:"typ"`
			Scope           string `json:"scope"`
			NotBefore       int64  `json:"nbf"`
		}
		if token.Claims(&claims) != nil || claims.AuthorizedParty != c.ClientID || claims.Type != "Bearer" || token.Subject == "" || (claims.NotBefore != 0 && time.Now().Before(time.Unix(claims.NotBefore, 0))) {
			return nil, mcpauth.ErrInvalidToken
		}
		return &mcpauth.TokenInfo{UserID: token.Subject, Scopes: strings.Fields(claims.Scope), Expiration: token.Expiry}, nil
	}
	return &Protection{
		Middleware: mcpauth.RequireBearerToken(verify, &mcpauth.RequireBearerTokenOptions{ResourceMetadataURL: u.String(), Scopes: c.Scopes}),
		Metadata:   mcpauth.ProtectedResourceMetadataHandler(&oauthex.ProtectedResourceMetadata{Resource: c.Resource, AuthorizationServers: []string{c.Issuer}, ScopesSupported: c.Scopes, BearerMethodsSupported: []string{"header"}}),
	}
}
