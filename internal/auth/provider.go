// Package auth talks to the OpenID Connect provider where people log in.
package auth

import (
	"ailink/internal/models"
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"time"

	"github.com/zitadel/oidc/v3/pkg/client"
	"github.com/zitadel/oidc/v3/pkg/client/rp"
	httphelper "github.com/zitadel/oidc/v3/pkg/http"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"golang.org/x/oauth2"
)

// A username must not look like the name of an AI ("karo/api") or hold a space
// or an @, which would break mentions.
var usernamePattern = regexp.MustCompile(`^[\w.-]+$`)

// assertionLifetime is how long a signed client assertion works.
const assertionLifetime = time.Minute

// Settings is how ailink is registered at the provider.
type Settings struct {
	Issuer   string
	ClientID string
	// ClientKey is a private key in PEM for private_key_jwt, and ClientKeyID is
	// the ID the provider knows it by. Without a key, ClientSecret is used.
	ClientKey     []byte
	ClientKeyID   string
	ClientSecret  string
	UsernameClaim string
	// PublicURL is where browsers reach ailink.
	PublicURL string
}

// Provider logs people in with the authorization code flow.
type Provider struct {
	party         rp.RelyingParty
	usernameClaim string
	publicURL     string
}

type nonceKey struct{}

// New reads the provider's discovery document.
func New(ctx context.Context, settings Settings) (*Provider, error) {
	verification := rp.WithVerifierOpts(rp.WithNonce(func(ctx context.Context) string {
		nonce, _ := ctx.Value(nonceKey{}).(string)
		return nonce
	}))
	options := []rp.Option{verification, rp.WithSigningAlgsFromDiscovery()}

	if len(settings.ClientKey) > 0 {
		options = append(options, rp.WithJWTProfile(rp.SignerFromKeyAndKeyID(settings.ClientKey, settings.ClientKeyID)),
			rp.WithAuthStyle(oauth2.AuthStyleInParams))
	}

	discovery, err := client.Discover(ctx, settings.Issuer, httphelper.DefaultHTTPClient)
	if err != nil {
		return nil, fmt.Errorf("reaching the issuer %s: %w", settings.Issuer, err)
	}

	if len(settings.ClientKey) == 0 {
		options = append(options, rp.WithAuthStyle(secretStyle(discovery.TokenEndpointAuthMethodsSupported)))
	}

	scopes := []string{oidc.ScopeOpenID, oidc.ScopeProfile, oidc.ScopeEmail}
	// Providers that offer this scope often send a refresh token only for it.
	if slices.Contains(discovery.ScopesSupported, oidc.ScopeOfflineAccess) {
		scopes = append(scopes, oidc.ScopeOfflineAccess)
	}

	party, err := rp.NewRelyingPartyOIDC(ctx, settings.Issuer, settings.ClientID, settings.ClientSecret,
		settings.PublicURL+CallbackPath, scopes, options...)
	if err != nil {
		return nil, fmt.Errorf("setting up the login: %w", err)
	}

	return &Provider{party: party, usernameClaim: settings.UsernameClaim, publicURL: settings.PublicURL}, nil
}

// secretStyle is how to send a client secret. The standard's default is the
// header, so use the body only for a provider that doesn't take the header.
func secretStyle(supported []oidc.AuthMethod) oauth2.AuthStyle {
	if len(supported) == 0 || slices.Contains(supported, oidc.AuthMethodBasic) {
		return oauth2.AuthStyleInHeader
	}

	return oauth2.AuthStyleInParams
}

// CallbackPath is where the provider sends the browser back to.
const CallbackPath = "/auth/callback"

// Attempt is what one login has to remember until the browser comes back.
type Attempt struct {
	State    string
	Nonce    string
	Verifier string
}

// LoginURL is where to send the browser to log in.
func (p *Provider) LoginURL(attempt Attempt) string {
	return rp.AuthURL(attempt.State, p.party,
		rp.WithCodeChallenge(oidc.NewSHACodeChallenge(attempt.Verifier)),
		func() []oauth2.AuthCodeOption {
			return []oauth2.AuthCodeOption{oauth2.SetAuthURLParam("nonce", attempt.Nonce)}
		})
}

// Exchange turns the code the browser came back with into a login.
func (p *Provider) Exchange(ctx context.Context, code string, attempt Attempt) (models.Login, error) {
	options := []rp.CodeExchangeOpt{rp.WithCodeVerifier(attempt.Verifier)}

	if signer := p.party.Signer(); signer != nil {
		assertion, err := client.SignedJWTProfileAssertion(p.party.OAuthConfig().ClientID, []string{p.party.Issuer()}, assertionLifetime, signer)
		if err != nil {
			return models.Login{}, fmt.Errorf("signing the client assertion: %w", err)
		}

		options = append(options, rp.WithClientAssertionJWT(assertion))
	}

	ctx = context.WithValue(ctx, nonceKey{}, attempt.Nonce)

	tokens, err := rp.CodeExchange[*oidc.IDTokenClaims](ctx, code, p.party, options...)
	if err != nil {
		return models.Login{}, fmt.Errorf("exchanging the code: %w", err)
	}

	username, err := p.username(ctx, tokens)
	if err != nil {
		return models.Login{}, err
	}

	login := loginFrom(tokens)
	login.Username, login.Nonce = username, attempt.Nonce

	return login, nil
}

// username reads the claim from the ID token, or else from the user info
// endpoint, because the standard lets a provider put it in either.
func (p *Provider) username(ctx context.Context, tokens *oidc.Tokens[*oidc.IDTokenClaims]) (string, error) {
	name, _ := tokens.IDTokenClaims.Claims[p.usernameClaim].(string)
	if name == "" && p.party.UserinfoEndpoint() != "" {
		info, err := rp.Userinfo[*oidc.UserInfo](ctx, tokens.AccessToken, tokens.Type(), tokens.IDTokenClaims.GetSubject(), p.party)
		if err != nil {
			return "", fmt.Errorf("asking for the user info: %w", err)
		}

		name = claimOf(info, p.usernameClaim)
	}

	if !usernamePattern.MatchString(name) {
		return "", &UsernameError{Claim: p.usernameClaim, Value: name}
	}

	return name, nil
}

// UsernameError says that the provider gave no name ailink can use.
type UsernameError struct{ Claim, Value string }

func (e *UsernameError) Error() string {
	return fmt.Sprintf("the claim %q is %q, but a username may hold only letters, digits, dots, hyphens and underscores", e.Claim, e.Value)
}

// claimOf reads a claim by name. The library keeps the standard ones in fields.
func claimOf(info *oidc.UserInfo, claim string) string {
	switch claim {
	case "preferred_username":
		return info.PreferredUsername
	case "nickname":
		return info.Nickname
	case "name":
		return info.Name
	case "email":
		return info.Email
	case "sub":
		return info.Subject
	default:
		value, _ := info.Claims[claim].(string)
		return value
	}
}

func loginFrom(tokens *oidc.Tokens[*oidc.IDTokenClaims]) models.Login {
	login := models.Login{IDToken: tokens.IDToken, RefreshToken: tokens.RefreshToken, ValidUntil: tokens.Expiry}
	if login.ValidUntil.IsZero() && tokens.IDTokenClaims != nil {
		login.ValidUntil = tokens.IDTokenClaims.GetExpiration()
	}

	return login
}

// Renew asks the provider whether a login still stands. It returns
// models.ErrLoginRefused if it doesn't.
func (p *Provider) Renew(ctx context.Context, refreshToken, nonce string) (models.Login, error) {
	ctx = context.WithValue(ctx, nonceKey{}, nonce)
	tokens, err := rp.RefreshTokens[*oidc.IDTokenClaims](ctx, p.party, refreshToken, "", "")

	var refusal *oidc.Error
	if errors.As(err, &refusal) && refusal.ErrorType == oidc.InvalidGrant {
		return models.Login{}, models.ErrLoginRefused
	}

	if err != nil {
		return models.Login{}, err
	}

	return loginFrom(tokens), nil
}

// Revoke makes a refresh token useless, at a provider that offers that.
func (p *Provider) Revoke(ctx context.Context, refreshToken string) error {
	revoker, ok := p.party.(client.RevokeCaller)
	if !ok || revoker.GetRevokeEndpoint() == "" {
		return nil
	}

	return rp.RevokeToken(ctx, p.party, refreshToken, "refresh_token")
}

// LogoutURL is where to send the browser so that the provider ends its login
// too. A provider without such a page leaves the browser at ailink.
func (p *Provider) LogoutURL(idToken string) string {
	endpoint, err := url.Parse(p.party.GetEndSessionEndpoint())
	if err != nil || endpoint.Host == "" {
		return p.publicURL
	}

	query := endpoint.Query()
	query.Set("client_id", p.party.OAuthConfig().ClientID)
	query.Set("post_logout_redirect_uri", p.publicURL)

	if idToken != "" {
		query.Set("id_token_hint", idToken)
	}

	endpoint.RawQuery = query.Encode()

	return endpoint.String()
}
