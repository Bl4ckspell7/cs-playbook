package steam_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/steam"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
)

var (
	now         = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	callback, _ = url.Parse("https://cs.example.org/auth/steam/callback")
)

const (
	state   = "the-state"
	steamID = "76561197960435530"
	key     = "0123456789ABCDEF0123456789ABCDEF"
)

// steamAnswer is an answer as Steam sends it back, recorded from a real sign-in with this site's
// return_to, nonce time and SteamID put in.
func steamAnswer() url.Values {
	return url.Values{
		"state":                 {state},
		"openid.ns":             {"http://specs.openid.net/auth/2.0"},
		"openid.mode":           {"id_res"},
		"openid.op_endpoint":    {"https://steamcommunity.com/openid/login"},
		"openid.claimed_id":     {"https://steamcommunity.com/openid/id/" + steamID},
		"openid.identity":       {"https://steamcommunity.com/openid/id/" + steamID},
		"openid.return_to":      {"https://cs.example.org/auth/steam/callback?state=" + state},
		"openid.response_nonce": {"2026-12-22T11:58:30Z7hRxP1G4H3Sp0Mul3G0zt2BtXxg="},
		"openid.assoc_handle":   {"1234567890"},
		"openid.signed":         {"signed,op_endpoint,claimed_id,identity,return_to,response_nonce,assoc_handle"},
		"openid.sig":            {"W0u5DRbtHE1GG0ZKXjerUZDUGmc="},
	}
}

// fakeSteam answers the provider's requests in place of Steam and keeps the last one.
type fakeSteam struct {
	status int
	body   string
	err    error
	wait   bool // block until the request's context ends
	last   *http.Request
	form   url.Values
	calls  int
}

func (f *fakeSteam) RoundTrip(req *http.Request) (*http.Response, error) {
	f.calls++
	f.last = req
	if req.Body != nil {
		b, _ := io.ReadAll(req.Body)
		f.form, _ = url.ParseQuery(string(b))
	}
	if f.wait {
		<-req.Context().Done()
		return nil, req.Context().Err()
	}
	if f.err != nil {
		return nil, f.err
	}
	status := f.status
	if status == 0 {
		status = http.StatusOK
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(f.body)), Header: http.Header{}}, nil
}

const valid = "ns:http://specs.openid.net/auth/2.0\nis_valid:true\n"

func provider(f *fakeSteam, apiKey string) *steam.Provider {
	return steam.New(steam.Options{Key: apiKey, Client: &http.Client{Transport: f}, Now: func() time.Time { return now }})
}

func verify(p *steam.Provider, q url.Values) (app.External, error) {
	return p.Verify(context.Background(), app.VerifyInput{State: state, Callback: callback, Query: q})
}

func TestStart(t *testing.T) {
	target, err := provider(&fakeSteam{}, "").Start(t.Context(), app.StartInput{State: state, Callback: callback, Hint: "ignored"})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(target)
	if err != nil {
		t.Fatal(err)
	}
	if got := u.Scheme + "://" + u.Host + u.Path; got != steam.Endpoint {
		t.Errorf("start goes to %q", got)
	}
	want := url.Values{
		"openid.ns":         {"http://specs.openid.net/auth/2.0"},
		"openid.mode":       {"checkid_setup"},
		"openid.return_to":  {"https://cs.example.org/auth/steam/callback?state=" + state},
		"openid.realm":      {"https://cs.example.org/"},
		"openid.identity":   {"http://specs.openid.net/auth/2.0/identifier_select"},
		"openid.claimed_id": {"http://specs.openid.net/auth/2.0/identifier_select"},
	}
	if got := u.Query(); got.Encode() != want.Encode() {
		t.Errorf("start query\n got %v\nwant %v", got, want)
	}
}

func TestVerifyAcceptsSteamsAnswer(t *testing.T) {
	f := &fakeSteam{body: valid}
	ext, err := verify(provider(f, ""), steamAnswer())
	if err != nil || ext != (app.External{Subject: steamID}) {
		t.Fatalf("Verify: %+v, %v", ext, err)
	}
	// check_authentication: Steam's endpoint, every openid field as received but the mode, nothing else.
	if f.last.Method != http.MethodPost || f.last.URL.String() != steam.Endpoint {
		t.Errorf("asked %s %s", f.last.Method, f.last.URL)
	}
	want := steamAnswer()
	want.Del("state")
	want.Set("openid.mode", "check_authentication")
	if f.form.Encode() != want.Encode() {
		t.Errorf("check_authentication sent\n%v\nwant\n%v", f.form, want)
	}
}

func TestVerifyRefuses(t *testing.T) {
	cases := map[string]func(q url.Values){
		"a cancel":          func(q url.Values) { q.Set("openid.mode", "cancel") },
		"another mode":      func(q url.Values) { q.Set("openid.mode", "setup_needed") },
		"another namespace": func(q url.Values) { q.Set("openid.ns", "http://openid.net/signon/1.1") },
		"another provider":  func(q url.Values) { q.Set("openid.op_endpoint", "https://evil.example/openid/login") },
		"another state": func(q url.Values) {
			q.Set("openid.return_to", "https://cs.example.org/auth/steam/callback?state=other")
		},
		"another site":              func(q url.Values) { q.Set("openid.return_to", "https://evil.example/auth/steam/callback?state="+state) },
		"claimed_id isn't identity": func(q url.Values) { q.Set("openid.identity", "https://steamcommunity.com/openid/id/76561197960435531") },
		"16 digits": func(q url.Values) {
			q.Set("openid.claimed_id", "https://steamcommunity.com/openid/id/7656119796043553")
			q.Set("openid.identity", "https://steamcommunity.com/openid/id/7656119796043553")
		},
		"another host": func(q url.Values) {
			q.Set("openid.claimed_id", "https://evil.example/openid/id/"+steamID)
			q.Set("openid.identity", "https://evil.example/openid/id/"+steamID)
		},
		"a nonce from 6 minutes ago": func(q url.Values) { q.Set("openid.response_nonce", "2026-12-22T11:54:00Zabc") },
		"a nonce from the future":    func(q url.Values) { q.Set("openid.response_nonce", "2026-12-22T12:02:00Zabc") },
		"a nonce without a time":     func(q url.Values) { q.Set("openid.response_nonce", "abc") },
		"a field twice": func(q url.Values) {
			q.Add("openid.claimed_id", "https://steamcommunity.com/openid/id/76561197960435531")
		},
	}
	for _, f := range []string{"op_endpoint", "claimed_id", "identity", "return_to", "response_nonce", "assoc_handle"} {
		cases[f+" unsigned"] = func(q url.Values) {
			q.Set("openid.signed", strings.ReplaceAll(q.Get("openid.signed"), ","+f, ""))
		}
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := &fakeSteam{body: valid}
			q := steamAnswer()
			change(q)
			if ext, err := verify(provider(f, ""), q); err == nil {
				t.Fatalf("accepted: %+v", ext)
			}
			if f.calls != 0 {
				t.Error("asked Steam about an answer that fails on its face")
			}
		})
	}
}

func TestVerifyNeedsSteamsWord(t *testing.T) {
	cases := map[string]*fakeSteam{
		"not valid":         {body: "ns:http://specs.openid.net/auth/2.0\nis_valid:false\n"},
		"no namespace":      {body: "is_valid:true\n"},
		"a server error":    {status: http.StatusInternalServerError, body: valid},
		"a redirect":        {status: http.StatusFound, body: valid},
		"no connection":     {err: errors.New("connection refused")},
		"an endless answer": {body: valid + strings.Repeat("x", 5000)},
	}
	for name, f := range cases {
		t.Run(name, func(t *testing.T) {
			if ext, err := verify(provider(f, ""), steamAnswer()); err == nil {
				t.Fatalf("accepted: %+v", ext)
			}
		})
	}
}

func TestVerifyGivesUpWithTheRequest(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	_, err := provider(&fakeSteam{wait: true}, "").Verify(ctx, app.VerifyInput{State: state, Callback: callback, Query: steamAnswer()})
	if err == nil {
		t.Fatal("no error")
	}
}

const summaries = `{"response":{"players":[{"steamid":"76561197960435530","communityvisibilitystate":3,
"profilestate":1,"personaname":"Robin ☆","profileurl":"https://steamcommunity.com/id/robin/",
"avatar":"https://avatars.steamstatic.com/x.jpg","personastate":0,"timecreated":1063407589}]}}`

func TestFindName(t *testing.T) {
	f := &fakeSteam{body: summaries}
	name, err := provider(f, key).FindName(t.Context(), steamID)
	if err != nil || name != "Robin ☆" {
		t.Fatalf("FindName: %q, %v", name, err)
	}
	if got := f.last.URL; got.Host != "api.steampowered.com" || got.Path != "/ISteamUser/GetPlayerSummaries/v2/" ||
		got.Query().Get("key") != key || got.Query().Get("steamids") != steamID {
		t.Errorf("asked %s", got.Redacted())
	}

	if name, err := provider(&fakeSteam{body: summaries}, key).FindName(t.Context(), "76561197960435531"); err != nil || name != "" {
		t.Errorf("another SteamID: %q, %v", name, err)
	}
	none := &fakeSteam{body: summaries}
	if name, err := provider(none, "").FindName(t.Context(), steamID); err != nil || name != "" || none.calls != 0 {
		t.Errorf("without a key: %q, %v, %d requests", name, err, none.calls)
	}
}

func TestFindNameNeverShowsTheKey(t *testing.T) {
	cases := map[string]*fakeSteam{
		"no connection":            {err: errors.New("dial tcp: lookup api.steampowered.com: no such host")},
		"an error quoting the key": {err: errors.New("bad request key=" + key)},
		"a server error":           {status: http.StatusForbidden},
		"broken JSON":              {body: "{"},
		"too long":                 {body: strings.Repeat(" ", 70<<10)},
	}
	for name, f := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := provider(f, key).FindName(t.Context(), steamID)
			if err == nil {
				t.Fatal("no error")
			}
			if strings.Contains(err.Error(), key) {
				t.Errorf("the error shows the key: %v", err)
			}
		})
	}
}
