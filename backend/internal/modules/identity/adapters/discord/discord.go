// Package discord signs people in with Discord's OAuth 2 provider: the authorization code grant with
// PKCE, for nothing but who they are.
package discord

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"golang.org/x/oauth2"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
)

// Name is the provider's name in URLs and the sign-in methods list.
const Name = "discord"

const (
	callTimeout   = 10 * time.Second
	maxUserAnswer = 64 << 10
	projectURL    = "https://github.com/Bl4ckspell7/cs-playbook"
)

// snowflake is the form of Discord's ids.
var snowflake = regexp.MustCompile(`^[0-9]{1,20}$`)

// Endpoints are the addresses of a Discord.
type Endpoints struct {
	Issuer string // what an answer's iss parameter names
	Auth   string // where the browser goes
	Token  string
	API    string
}

var discordCom = Endpoints{ //nolint:gosec // addresses, no credentials
	Issuer: "https://discord.com",
	Auth:   "https://discord.com/oauth2/authorize",
	Token:  "https://discord.com/api/oauth2/token",
	API:    "https://discord.com/api/v10",
}

// Options configures a Provider.
type Options struct {
	// ClientID and ClientSecret are those of the instance's own Discord application.
	ClientID, ClientSecret string
	// Version is this build's, for the User-Agent.
	Version string
	// Endpoints is zero for Discord itself. Only the dev build's fake Discord changes it.
	Endpoints Endpoints
	// Client makes the requests to Discord; nil means http.DefaultTransport. Redirects are never
	// followed: Discord answers both calls directly.
	Client *http.Client
}

// Provider is Discord sign-in.
type Provider struct {
	config oauth2.Config // without the redirect URL, which each sign-in brings
	at     Endpoints
	client *http.Client
}

var _ app.LoginProvider = (*Provider)(nil)

// New returns the Discord provider.
func New(o Options) *Provider {
	at := cmp.Or(o.Endpoints, discordCom)
	client := http.Client{}
	if o.Client != nil {
		client = *o.Client
	}
	client.Transport = userAgent{next: client.Transport, value: fmt.Sprintf("DiscordBot (%s, %s)", projectURL, o.Version)}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Provider{
		config: oauth2.Config{
			ClientID:     o.ClientID,
			ClientSecret: o.ClientSecret,
			Endpoint:     oauth2.Endpoint{AuthURL: at.Auth, TokenURL: at.Token, AuthStyle: oauth2.AuthStyleInHeader},
			Scopes:       []string{"identify"},
		},
		at:     at,
		client: &client,
	}
}

// userAgent names the app to Discord, which may block API clients that don't say who they are.
type userAgent struct {
	next  http.RoundTripper
	value string
}

func (u userAgent) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context()) // a RoundTripper may not change the caller's request
	req.Header.Set("User-Agent", u.value)
	if u.next == nil {
		return http.DefaultTransport.RoundTrip(req)
	}
	return u.next.RoundTrip(req)
}

// Name implements app.LoginProvider.
func (*Provider) Name() string { return Name }

// Start implements app.LoginProvider: an authorization request. Someone who allowed it before is
// sent straight back (prompt=none).
func (p *Provider) Start(_ context.Context, in app.StartInput) (string, error) {
	config := p.config
	config.RedirectURL = in.Callback.String()
	return config.AuthCodeURL(in.State, oauth2.S256ChallengeOption(in.Verifier), oauth2.SetAuthURLParam("prompt", "none")), nil
}

// Verify implements app.LoginProvider: it trades the answer's code for a token and asks Discord whose
// it is. The token serves that one question and is not kept. Nor is it revoked: that would take the
// person's permission back, and Discord would ask for it again at every sign-in.
func (p *Provider) Verify(ctx context.Context, in app.VerifyInput) (app.External, error) {
	if reason := in.Query.Get("error"); reason != "" {
		return app.External{}, fmt.Errorf("discord: refused: %.100q", reason)
	}
	if in.Query.Has("iss") && in.Query.Get("iss") != p.at.Issuer {
		return app.External{}, fmt.Errorf("discord: answer from %.100q", in.Query.Get("iss"))
	}
	code := in.Query.Get("code")
	if code == "" {
		return app.External{}, errors.New("discord: no code in the answer")
	}
	config := p.config
	config.RedirectURL = in.Callback.String()
	token, err := p.exchange(ctx, config, code, in.Verifier)
	if err != nil {
		return app.External{}, err
	}
	return p.whoami(ctx, token)
}

// exchange trades code for a token. Only whoever holds the verifier behind the start's challenge can.
func (p *Provider) exchange(ctx context.Context, config oauth2.Config, code, verifier string) (*oauth2.Token, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	token, err := config.Exchange(context.WithValue(ctx, oauth2.HTTPClient, p.client), code, oauth2.VerifierOption(verifier))
	var refused *oauth2.RetrieveError
	if errors.As(err, &refused) {
		// Its own text quotes the whole answer, which may be a page of HTML.
		return nil, fmt.Errorf("discord: trade the code: status %d, %.100q", refused.Response.StatusCode, refused.ErrorCode)
	}
	if err != nil {
		return nil, fmt.Errorf("discord: trade the code: %w", err)
	}
	return token, nil
}

// whoami asks whose token it is.
func (p *Provider) whoami(ctx context.Context, token *oauth2.Token) (app.External, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.at.API+"/users/@me", nil)
	if err != nil {
		return app.External{}, err
	}
	token.SetAuthHeader(req)
	resp, err := p.client.Do(req)
	if err != nil {
		return app.External{}, fmt.Errorf("discord: ask who it is: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return app.External{}, fmt.Errorf("discord: ask who it is: status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxUserAnswer+1))
	if err != nil {
		return app.External{}, fmt.Errorf("discord: ask who it is: %w", err)
	}
	if len(body) > maxUserAnswer {
		return app.External{}, fmt.Errorf("discord: ask who it is: answer longer than %d bytes", maxUserAnswer)
	}
	var user struct {
		ID         string `json:"id"`
		Username   string `json:"username"`
		GlobalName string `json:"global_name"` // null when they set none
	}
	if err := json.Unmarshal(body, &user); err != nil {
		return app.External{}, fmt.Errorf("discord: ask who it is: %w", err)
	}
	if !snowflake.MatchString(user.ID) {
		return app.External{}, fmt.Errorf("discord: %.100q is no user id", user.ID)
	}
	return app.External{Subject: user.ID, Name: cmp.Or(user.GlobalName, user.Username), Handle: user.Username}, nil
}
