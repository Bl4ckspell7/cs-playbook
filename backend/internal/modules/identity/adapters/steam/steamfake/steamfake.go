// Package steamfake stands in for Steam in development builds, so the end-to-end tests can sign in
// with "Steam" through the real adapter and all its checks. Its sign-in page asks for any SteamID
// and name; its answers are signed with a key of its own, which only its check_authentication
// accepts. Only backend/internal/cli/devlogin.go imports it: release builds don't contain it.
package steamfake

import (
	"crypto/hmac"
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
	"time"
)

// Prefix is where the fake serves, on the app's own origin.
const Prefix = "/auth/fake-steam"

const (
	openIDNS     = "http://specs.openid.net/auth/2.0"
	claimedIDFmt = "https://steamcommunity.com/openid/id/%s"
	signedFields = "signed,op_endpoint,claimed_id,identity,return_to,response_nonce,assoc_handle"
)

var steamID = regexp.MustCompile(`^[0-9]{17}$`)

// Fake is the stand-in. It serves the sign-in page to the browser (Mount) and Steam's server-side
// calls to the adapter (Client), within this process.
type Fake struct {
	publicURL string
	key       []byte

	mu    sync.Mutex
	names map[string]string // SteamID → the name typed in, for GetPlayerSummaries
}

// New returns a fake for an app served at publicURL.
func New(publicURL string) *Fake {
	key := make([]byte, 32)
	_, _ = rand.Read(key) // never fails
	return &Fake{publicURL: strings.TrimRight(publicURL, "/"), key: key, names: map[string]string{}}
}

// Endpoint is the fake's OpenID endpoint, for steam.Options.Endpoint.
func (f *Fake) Endpoint() string { return f.publicURL + Prefix + "/login" }

// APIBase is the fake's Web API, for steam.Options.APIBase.
func (f *Fake) APIBase() string { return f.publicURL + Prefix + "/api" }

// Client is an HTTP client whose requests the fake answers itself, for steam.Options.Client.
func (f *Fake) Client() *http.Client { return &http.Client{Transport: transport{f}} }

// Mount adds the browser's pages to mux.
func (f *Fake) Mount(mux *http.ServeMux) {
	mux.HandleFunc("GET "+Prefix+"/login", f.page)
	mux.HandleFunc("GET "+Prefix+"/approve", f.approve)
}

var pageTmpl = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Fake Steam sign-in</title>
<style>body{font:16px/1.5 sans-serif;max-width:28rem;margin:2rem auto;padding:0 1rem}label,input,button{display:block;width:100%;margin-top:.5rem}input,button{font:inherit;padding:.5rem;box-sizing:border-box}</style>
</head>
<body>
<h1>Fake Steam</h1>
<p>Development only: sign in as any Steam account.</p>
<form method="get" action="{{.Action}}">
<input type="hidden" name="return_to" value="{{.ReturnTo}}">
<label for="steamid">SteamID</label>
<input id="steamid" name="steamid" value="{{.SteamID}}" required pattern="[0-9]{17}" inputmode="numeric">
<label for="name">Steam name</label>
<input id="name" name="name" value="Fake Player" maxlength="64">
<button type="submit">Sign in</button>
</form>
</body>
</html>
`))

// page is Steam's sign-in page: it takes a checkid_setup request back to the site that sent it.
func (f *Fake) page(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	returnTo := q.Get("openid.return_to")
	if q.Get("openid.mode") != "checkid_setup" || !strings.HasPrefix(returnTo, f.publicURL+"/") {
		http.Error(w, "not a sign-in request for this site", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Security-Policy",
		"default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = pageTmpl.Execute(w, map[string]string{"Action": Prefix + "/approve", "ReturnTo": returnTo, "SteamID": randomSteamID()})
}

// randomSteamID is a SteamID64 nobody signed in with yet, most likely.
func randomSteamID() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000_000)) // never fails
	return fmt.Sprintf("76561198%09d", n.Int64())
}

// approve sends the browser back with a signed id_res answer, as Steam does.
func (f *Fake) approve(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	id, name, returnTo := q.Get("steamid"), strings.TrimSpace(q.Get("name")), q.Get("return_to")
	back, err := url.Parse(returnTo)
	if !steamID.MatchString(id) || err != nil || !strings.HasPrefix(returnTo, f.publicURL+"/") {
		http.Error(w, "a SteamID has 17 digits", http.StatusBadRequest)
		return
	}
	f.mu.Lock()
	f.names[id] = name
	f.mu.Unlock()

	fields := map[string]string{
		"ns":             openIDNS,
		"mode":           "id_res",
		"op_endpoint":    f.Endpoint(),
		"claimed_id":     fmt.Sprintf(claimedIDFmt, id),
		"identity":       fmt.Sprintf(claimedIDFmt, id),
		"return_to":      returnTo,
		"response_nonce": time.Now().UTC().Format("2006-01-02T15:04:05Z") + randomSteamID(),
		"assoc_handle":   "1234567890",
		"signed":         signedFields,
	}
	fields["sig"] = f.sign(fields)
	bq := back.Query()
	for k, v := range fields {
		bq.Set("openid."+k, v)
	}
	back.RawQuery = bq.Encode()
	w.Header().Set("Referrer-Policy", "no-referrer")
	http.Redirect(w, r, back.String(), http.StatusSeeOther) //nolint:gosec // return_to is on this site, checked above
}

// sign is the signature over the signed fields in OpenID's key-value form.
func (f *Fake) sign(fields map[string]string) string {
	mac := hmac.New(sha256.New, f.key)
	for k := range strings.SplitSeq(fields["signed"], ",") {
		_, _ = fmt.Fprintf(mac, "%s:%s\n", k, fields[k])
	}
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// transport answers the adapter's calls to Steam without the network.
type transport struct{ f *Fake }

func (t transport) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	switch {
	case req.Method == http.MethodPost && req.URL.Path == Prefix+"/login":
		t.f.checkAuthentication(rec, req)
	case req.Method == http.MethodGet && req.URL.Path == Prefix+"/api/ISteamUser/GetPlayerSummaries/v2/":
		t.f.playerSummaries(rec, req)
	default:
		http.NotFound(rec, req)
	}
	return rec.Result(), nil
}

// checkAuthentication says whether the fake signed these fields, as Steam's does for its own.
func (f *Fake) checkAuthentication(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil || r.PostForm.Get("openid.mode") != "check_authentication" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	fields := map[string]string{}
	for k := range r.PostForm {
		fields[strings.TrimPrefix(k, "openid.")] = r.PostForm.Get(k)
	}
	valid := fields["signed"] == signedFields && hmac.Equal([]byte(fields["sig"]), []byte(f.sign(fields)))
	_, _ = fmt.Fprintf(w, "ns:%s\nis_valid:%t\n", openIDNS, valid)
}

// playerSummaries answers GetPlayerSummaries with the name typed in on the sign-in page.
func (f *Fake) playerSummaries(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("steamids")
	f.mu.Lock()
	name, ok := f.names[id]
	f.mu.Unlock()
	type player struct {
		SteamID     string `json:"steamid"`
		PersonaName string `json:"personaname"`
	}
	var answer struct {
		Response struct {
			Players []player `json:"players"`
		} `json:"response"`
	}
	answer.Response.Players = []player{}
	if ok {
		answer.Response.Players = append(answer.Response.Players, player{SteamID: id, PersonaName: name})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(answer)
}
