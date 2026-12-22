// Package steam signs people in with Steam's OpenID 2.0 provider and looks up their Steam name
// through the Steam Web API.
package steam

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
)

// Name is the provider's name in URLs and the sign-in methods list.
const Name = "steam"

// Steam's endpoints.
const (
	Endpoint = "https://steamcommunity.com/openid/login"
	APIBase  = "https://api.steampowered.com"
)

const (
	openIDNS       = "http://specs.openid.net/auth/2.0"
	identifierAny  = "http://specs.openid.net/auth/2.0/identifier_select"
	checkTimeout   = 10 * time.Second
	nameTimeout    = 5 * time.Second
	maxCheckAnswer = 4 << 10
	maxNameAnswer  = 64 << 10
	// A nonce older than this is refused; the flow behind it is gone long before anyway.
	maxNonceAge = 5 * time.Minute
	// How far Steam's clock may run ahead of ours.
	maxClockSkew = time.Minute
)

// claimedID is the only identity Steam vouches for: a SteamID64.
var claimedID = regexp.MustCompile(`^https://steamcommunity\.com/openid/id/([0-9]{17})$`)

// mustSign lists the fields Steam's signature has to cover, or an answer could swap them.
var mustSign = []string{"op_endpoint", "claimed_id", "identity", "return_to", "response_nonce", "assoc_handle"}

// Options configures a Provider.
type Options struct {
	// Endpoint is the OpenID provider; "" means Steam's. Only the dev build's fake Steam changes it.
	Endpoint string
	// APIBase is the Steam Web API; "" means Steam's.
	APIBase string
	// Key is the Steam Web API key; without one FindName offers no names.
	Key string
	// Client makes the requests to Steam; nil means http.DefaultTransport. Redirects are never
	// followed: Steam answers both calls directly.
	Client *http.Client
	// Now is nil for time.Now.
	Now func() time.Time
}

// Provider is Steam sign-in.
type Provider struct {
	endpoint string
	apiBase  string
	key      string
	client   *http.Client
	now      func() time.Time
}

var (
	_ app.LoginProvider = (*Provider)(nil)
	_ app.NameFinder    = (*Provider)(nil)
)

// New returns the Steam provider.
func New(o Options) *Provider {
	p := &Provider{endpoint: o.Endpoint, apiBase: o.APIBase, key: o.Key, now: o.Now}
	if p.endpoint == "" {
		p.endpoint = Endpoint
	}
	if p.apiBase == "" {
		p.apiBase = APIBase
	}
	client := http.Client{}
	if o.Client != nil {
		client = *o.Client
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	p.client = &client
	if p.now == nil {
		p.now = time.Now
	}
	return p
}

// Name implements app.LoginProvider.
func (*Provider) Name() string { return Name }

// returnTo is where Steam sends the browser back: the callback with the state, so the signed answer
// is tied to this browser's flow.
func returnTo(callback *url.URL, state string) string {
	u := *callback
	u.RawQuery = url.Values{"state": {state}}.Encode()
	u.Fragment = ""
	return u.String()
}

// Start implements app.LoginProvider: a checkid_setup request, which lets the person pick their
// Steam account.
func (p *Provider) Start(_ context.Context, in app.StartInput) (string, error) {
	realm := url.URL{Scheme: in.Callback.Scheme, Host: in.Callback.Host, Path: "/"}
	q := url.Values{
		"openid.ns":         {openIDNS},
		"openid.mode":       {"checkid_setup"},
		"openid.return_to":  {returnTo(in.Callback, in.State)},
		"openid.realm":      {realm.String()},
		"openid.identity":   {identifierAny},
		"openid.claimed_id": {identifierAny},
	}
	return p.endpoint + "?" + q.Encode(), nil
}

// Verify implements app.LoginProvider: it checks the answer as OpenID 2.0 §11 asks, then lets Steam
// confirm its signature. The subject is the SteamID64.
func (p *Provider) Verify(ctx context.Context, in app.VerifyInput) (app.External, error) {
	fields := url.Values{}
	for k, v := range in.Query {
		if !strings.HasPrefix(k, "openid.") {
			continue
		}
		if len(v) != 1 {
			return app.External{}, fmt.Errorf("steam: %s given %d times", k, len(v))
		}
		fields[k] = v
	}
	get := func(name string) string { return fields.Get("openid." + name) }

	switch mode := get("mode"); {
	case mode == "cancel":
		return app.External{}, errors.New("steam: the sign-in was cancelled")
	case mode != "id_res":
		return app.External{}, fmt.Errorf("steam: mode %q", mode)
	case get("ns") != openIDNS:
		return app.External{}, fmt.Errorf("steam: namespace %q", get("ns"))
	case get("op_endpoint") != p.endpoint:
		return app.External{}, fmt.Errorf("steam: answer from %q", get("op_endpoint"))
	case get("return_to") != returnTo(in.Callback, in.State):
		return app.External{}, errors.New("steam: the answer is for another return_to")
	case get("claimed_id") != get("identity"):
		return app.External{}, errors.New("steam: claimed_id and identity differ")
	}
	m := claimedID.FindStringSubmatch(get("claimed_id"))
	if m == nil {
		return app.External{}, fmt.Errorf("steam: claimed_id %q is no SteamID", get("claimed_id"))
	}
	signed := strings.Split(get("signed"), ",")
	for _, f := range mustSign {
		if !slices.Contains(signed, f) {
			return app.External{}, fmt.Errorf("steam: %s is not signed", f)
		}
	}
	if err := p.checkNonce(get("response_nonce")); err != nil {
		return app.External{}, err
	}
	if err := p.checkAuthentication(ctx, fields); err != nil {
		return app.External{}, err
	}
	return app.External{Subject: m[1]}, nil
}

// checkNonce refuses a nonce that is too old or from the future. Replays need no list of nonces: the
// signed return_to carries the state of a flow that is used once.
func (p *Provider) checkNonce(nonce string) error {
	const layout = "2006-01-02T15:04:05Z"
	if len(nonce) < len(layout) || len(nonce) > 255 {
		return fmt.Errorf("steam: nonce %q", nonce)
	}
	at, err := time.Parse(layout, nonce[:len(layout)])
	if err != nil {
		return fmt.Errorf("steam: nonce time: %w", err)
	}
	now := p.now()
	if now.Sub(at) > maxNonceAge || at.Sub(now) > maxClockSkew {
		return fmt.Errorf("steam: nonce from %s, now is %s", at.Format(time.RFC3339), now.UTC().Format(time.RFC3339))
	}
	return nil
}

// checkAuthentication asks Steam whether it signed these fields (OpenID 2.0 §11.4.2). It always asks
// the configured endpoint, never one the answer names.
func (p *Provider) checkAuthentication(ctx context.Context, fields url.Values) error {
	form := url.Values{}
	for k, v := range fields {
		form[k] = v
	}
	form.Set("openid.mode", "check_authentication")

	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	body, err := p.do(req, maxCheckAnswer)
	if err != nil {
		return fmt.Errorf("steam: check_authentication: %w", err)
	}
	answer := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(body))
	for sc.Scan() {
		if k, v, ok := strings.Cut(sc.Text(), ":"); ok {
			answer[k] = v
		}
	}
	if answer["ns"] != openIDNS || answer["is_valid"] != "true" {
		return errors.New("steam: check_authentication says the answer is not valid")
	}
	return nil
}

// do sends req and returns the body of a 200 answer of at most limit bytes. Its errors never carry
// the request's URL, which may hold the Web API key.
func (p *Provider) do(req *http.Request, limit int64) ([]byte, error) {
	resp, err := p.client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return nil, errors.New(p.redact(err.Error()))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, errors.New(p.redact(err.Error()))
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("answer longer than %d bytes", limit)
	}
	return body, nil
}

// redact hides the key in an error text, should one ever quote it.
func (p *Provider) redact(s string) string {
	if p.key == "" {
		return s
	}
	return strings.ReplaceAll(s, p.key, "[key]")
}

// FindName implements app.NameFinder: the Steam name of the account behind a SteamID64, from the
// Web API. Without a key it offers none.
func (p *Provider) FindName(ctx context.Context, steamID string) (string, error) {
	if p.key == "" {
		return "", nil
	}
	ctx, cancel := context.WithTimeout(ctx, nameTimeout)
	defer cancel()
	q := url.Values{"key": {p.key}, "steamids": {steamID}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		p.apiBase+"/ISteamUser/GetPlayerSummaries/v2/?"+q.Encode(), nil)
	if err != nil {
		return "", errors.New("steam: player summaries: bad request")
	}
	body, err := p.do(req, maxNameAnswer)
	if err != nil {
		return "", fmt.Errorf("steam: player summaries: %w", err)
	}
	var answer struct {
		Response struct {
			Players []struct {
				SteamID     string `json:"steamid"`
				PersonaName string `json:"personaname"`
			} `json:"players"`
		} `json:"response"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return "", fmt.Errorf("steam: player summaries: %w", err)
	}
	for _, pl := range answer.Response.Players {
		if pl.SteamID == steamID {
			return pl.PersonaName, nil
		}
	}
	return "", nil
}
