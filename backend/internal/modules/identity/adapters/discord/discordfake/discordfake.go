// Package discordfake stands in for Discord in development builds, so the end-to-end tests can sign in
// with "Discord" through the real adapter. Its consent page asks who to be; its token endpoint is as
// strict as Discord's about the client, the code and the PKCE verifier. Only
// backend/internal/cli/devlogin.go imports it: release builds don't contain it.
package discordfake

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/discord"
)

// Prefix is where the fake serves, on the app's own origin.
const Prefix = "/auth/fake-discord"

// The fake knows one application.
const (
	clientID     = "100000000000000001"
	clientSecret = "fake-client-secret" //nolint:gosec // opens nothing but this fake
)

var snowflake = regexp.MustCompile(`^[0-9]{17,20}$`)

// person is a user object of Discord's API.
type person struct {
	ID         string  `json:"id"`
	Username   string  `json:"username"`
	GlobalName *string `json:"global_name"`
}

// grant is what a code stands for until it is traded.
type grant struct {
	who         person
	redirectURI string
	challenge   string
}

// Fake is the stand-in. It serves the consent page to the browser (Mount) and Discord's API to the
// adapter (Options), within this process.
type Fake struct {
	publicURL string

	mu     sync.Mutex
	codes  map[string]grant
	tokens map[string]person
}

// New returns a fake for an app served at publicURL.
func New(publicURL string) *Fake {
	return &Fake{publicURL: strings.TrimRight(publicURL, "/"), codes: map[string]grant{}, tokens: map[string]person{}}
}

// Options points the adapter at the fake, with the credentials of its one application.
func (f *Fake) Options() discord.Options {
	base := f.publicURL + Prefix
	return discord.Options{
		ClientID: clientID, ClientSecret: clientSecret, Version: "dev",
		Endpoints: discord.Endpoints{Issuer: base, Auth: base + "/authorize", Token: base + "/token", API: base + "/api"},
		Client:    &http.Client{Transport: transport{f}},
	}
}

// Mount adds the browser's pages to mux.
func (f *Fake) Mount(mux *http.ServeMux) {
	mux.HandleFunc("GET "+Prefix+"/authorize", f.page)
	mux.HandleFunc("GET "+Prefix+"/answer", f.answer)
}

var pageTmpl = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Fake Discord sign-in</title>
<style>body{font:16px/1.5 sans-serif;max-width:28rem;margin:2rem auto;padding:0 1rem}label,input,button{display:block;width:100%;margin-top:.5rem}input,button{font:inherit;padding:.5rem;box-sizing:border-box}</style>
</head>
<body>
<h1>Fake Discord</h1>
<p>Development only: sign in as any Discord account.</p>
<form method="get" action="{{.Action}}">
<input type="hidden" name="redirect_uri" value="{{.RedirectURI}}">
<input type="hidden" name="state" value="{{.State}}">
<input type="hidden" name="code_challenge" value="{{.Challenge}}">
<label for="id">Discord ID</label>
<input id="id" name="id" value="{{.ID}}" required pattern="[0-9]{17,20}" inputmode="numeric">
<label for="username">Discord username</label>
<input id="username" name="username" value="fake.player" maxlength="32" required>
<label for="global_name">Discord display name</label>
<input id="global_name" name="global_name" value="Fake Player" maxlength="32">
<button type="submit">Authorize</button>
<button type="submit" name="deny" value="1" formnovalidate>Cancel</button>
</form>
</body>
</html>
`))

// page is Discord's consent page, for an authorization request that Discord would take.
func (f *Fake) page(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("response_type") != "code" || q.Get("client_id") != clientID || q.Get("scope") != "identify" ||
		q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" ||
		!strings.HasPrefix(q.Get("redirect_uri"), f.publicURL+"/") {
		http.Error(w, "not an authorization request of this app", http.StatusBadRequest)
		return
	}
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000_000_000_000)) // never fails
	w.Header().Set("Content-Security-Policy",
		"default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = pageTmpl.Execute(w, map[string]string{
		"Action": Prefix + "/answer", "RedirectURI": q.Get("redirect_uri"), "State": q.Get("state"),
		"Challenge": q.Get("code_challenge"), "ID": fmt.Sprintf("800%015d", n.Int64()),
	})
}

// answer sends the browser back with a code for the person typed in, or with their refusal.
func (f *Fake) answer(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	back, err := url.Parse(q.Get("redirect_uri"))
	if err != nil || !strings.HasPrefix(q.Get("redirect_uri"), f.publicURL+"/") {
		http.Error(w, "not a redirect URI of this app", http.StatusBadRequest)
		return
	}
	out := url.Values{"state": {q.Get("state")}, "iss": {f.publicURL + Prefix}}
	if q.Has("deny") {
		out.Set("error", "access_denied")
	} else {
		who := person{ID: q.Get("id"), Username: strings.TrimSpace(q.Get("username"))}
		if name := strings.TrimSpace(q.Get("global_name")); name != "" {
			who.GlobalName = &name
		}
		if !snowflake.MatchString(who.ID) || who.Username == "" {
			http.Error(w, "a Discord ID has 17 to 20 digits, and there has to be a username", http.StatusBadRequest)
			return
		}
		code := rand.Text()
		f.mu.Lock()
		f.codes[code] = grant{who: who, redirectURI: q.Get("redirect_uri"), challenge: q.Get("code_challenge")}
		f.mu.Unlock()
		out.Set("code", code)
	}
	back.RawQuery = out.Encode()
	w.Header().Set("Referrer-Policy", "no-referrer")
	http.Redirect(w, r, back.String(), http.StatusSeeOther) //nolint:gosec // redirect_uri is on this site, checked above
}

// transport answers the adapter's calls to Discord without the network.
type transport struct{ f *Fake }

func (t transport) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	switch {
	case !strings.HasPrefix(req.UserAgent(), "DiscordBot ("): // Discord may block these, so the fake always does
		http.Error(rec, "who are you?", http.StatusForbidden)
	case req.Method == http.MethodPost && req.URL.Path == Prefix+"/token":
		t.f.token(rec, req)
	case req.Method == http.MethodGet && req.URL.Path == Prefix+"/api/users/@me":
		t.f.whoami(rec, req)
	default:
		http.NotFound(rec, req)
	}
	return rec.Result(), nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// token trades a code, once, with the application that asked for it and holds its verifier.
func (f *Fake) token(w http.ResponseWriter, r *http.Request) {
	if id, secret, ok := r.BasicAuth(); !ok || id != clientID || secret != clientSecret {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_client"})
		return
	}
	code := r.PostFormValue("code")
	f.mu.Lock()
	defer f.mu.Unlock()
	g, ok := f.codes[code]
	delete(f.codes, code)
	sum := sha256.Sum256([]byte(r.PostFormValue("code_verifier")))
	if !ok || r.PostFormValue("grant_type") != "authorization_code" || r.PostFormValue("redirect_uri") != g.redirectURI ||
		base64.RawURLEncoding.EncodeToString(sum[:]) != g.challenge {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}
	token := rand.Text()
	f.tokens[token] = g.who
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": token, "token_type": "Bearer", "expires_in": 604800, "scope": "identify",
	})
}

// whoami is GET /users/@me.
func (f *Fake) whoami(w http.ResponseWriter, r *http.Request) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	f.mu.Lock()
	who, ok := f.tokens[token]
	f.mu.Unlock()
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "401: Unauthorized"})
		return
	}
	writeJSON(w, http.StatusOK, who)
}
