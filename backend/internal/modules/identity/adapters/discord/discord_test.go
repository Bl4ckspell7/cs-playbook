package discord_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/discord"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
)

const (
	callback = "https://cs.example.org/auth/discord/callback"
	state    = "the-state"
	verifier = "a-verifier-of-43-characters-is-the-shortest"
	clientID = "157730590492196864"
	secret   = "the-client-secret"
	agent    = "DiscordBot (https://github.com/Bl4ckspell7/cs-playbook, 1.2.3)"

	tokenAnswer = `{"access_token":"the-token","token_type":"Bearer","expires_in":604800,"refresh_token":"r","scope":"identify"}`
	userAnswer  = `{"id":"80351110224678912","username":"robin.cs","discriminator":"0","global_name":"Robin ☆","avatar":null}`
)

type reply struct {
	status int // 0 means 200
	body   string
	err    error
	wait   bool // block until the request's context ends
}

// fakeDiscord answers the provider's requests in place of Discord and keeps them.
type fakeDiscord struct {
	token, user reply
	asked       []*http.Request
	form        url.Values // of the token request
}

func working() *fakeDiscord {
	return &fakeDiscord{token: reply{body: tokenAnswer}, user: reply{body: userAnswer}}
}

func (f *fakeDiscord) RoundTrip(req *http.Request) (*http.Response, error) {
	f.asked = append(f.asked, req)
	r := f.user
	if req.URL.String() == "https://discord.com/api/oauth2/token" {
		r = f.token
		b, _ := io.ReadAll(req.Body)
		f.form, _ = url.ParseQuery(string(b))
	}
	if r.wait {
		<-req.Context().Done()
		return nil, req.Context().Err()
	}
	if r.err != nil {
		return nil, r.err
	}
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return &http.Response{
		StatusCode: r.status, Status: http.StatusText(r.status), Request: req,
		Body:   io.NopCloser(strings.NewReader(r.body)),
		Header: http.Header{"Content-Type": {"application/json"}, "Location": {"https://evil.example/"}},
	}, nil
}

func provider(f *fakeDiscord) *discord.Provider {
	return discord.New(discord.Options{
		ClientID: clientID, ClientSecret: secret, Version: "1.2.3", Client: &http.Client{Transport: f},
	})
}

func verify(ctx context.Context, f *fakeDiscord, q url.Values) (app.External, error) {
	cb, _ := url.Parse(callback)
	return provider(f).Verify(ctx, app.VerifyInput{State: state, Verifier: verifier, Callback: cb, Query: q})
}

func answer() url.Values {
	return url.Values{"code": {"the-code"}, "state": {state}, "iss": {"https://discord.com"}}
}

func TestStart(t *testing.T) {
	cb, _ := url.Parse(callback)
	target, err := provider(working()).Start(t.Context(), app.StartInput{State: state, Verifier: verifier, Callback: cb, Hint: "ignored"})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(target)
	if err != nil {
		t.Fatal(err)
	}
	if got := u.Scheme + "://" + u.Host + u.Path; got != "https://discord.com/oauth2/authorize" {
		t.Errorf("start goes to %q", got)
	}
	sum := sha256.Sum256([]byte(verifier))
	want := url.Values{
		"response_type":         {"code"},
		"client_id":             {clientID},
		"scope":                 {"identify"},
		"state":                 {state},
		"redirect_uri":          {callback},
		"prompt":                {"none"},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(sum[:])},
		"code_challenge_method": {"S256"},
	}
	if got := u.Query(); got.Encode() != want.Encode() {
		t.Errorf("start query\n got %v\nwant %v", got, want)
	}
	for _, private := range []string{verifier, secret} {
		if strings.Contains(target, private) {
			t.Errorf("the start URL shows %q", private)
		}
	}
}

func TestVerifyAsksWhoseCodeItIs(t *testing.T) {
	f := working()
	who, err := verify(t.Context(), f, answer())
	if err != nil || who != (app.External{Subject: "80351110224678912", Name: "Robin ☆", Handle: "robin.cs"}) {
		t.Fatalf("Verify: %+v, %v", who, err)
	}
	if len(f.asked) != 2 {
		t.Fatalf("%d requests, want the token and the person", len(f.asked))
	}

	token := f.asked[0]
	want := url.Values{
		"grant_type": {"authorization_code"}, "code": {"the-code"}, "redirect_uri": {callback}, "code_verifier": {verifier},
	}
	if token.Method != http.MethodPost || f.form.Encode() != want.Encode() {
		t.Errorf("token request: %s %v, want %v", token.Method, f.form, want)
	}
	if id, pw, ok := token.BasicAuth(); !ok || id != clientID || pw != secret {
		t.Errorf("client credentials %q, %q, %v", id, pw, ok)
	}

	user := f.asked[1]
	if user.Method != http.MethodGet || user.URL.String() != "https://discord.com/api/v10/users/@me" ||
		user.Header.Get("Authorization") != "Bearer the-token" {
		t.Errorf("asked who it is: %s %s with %v", user.Method, user.URL, user.Header)
	}
	for _, req := range f.asked {
		if got := req.Header.Get("User-Agent"); got != agent {
			t.Errorf("%s: User-Agent %q, want %q", req.URL.Path, got, agent)
		}
	}
}

func TestPeopleWithoutADisplayName(t *testing.T) {
	f := working()
	f.user.body = `{"id":"1","username":"robin.cs","global_name":null}`
	if who, err := verify(t.Context(), f, answer()); err != nil || who != (app.External{Subject: "1", Name: "robin.cs", Handle: "robin.cs"}) {
		t.Errorf("%+v, %v", who, err)
	}
}

func TestAnswersRefusedOnTheirFace(t *testing.T) {
	cases := map[string]func(q url.Values){
		"the person said no":   func(q url.Values) { q.Set("error", "access_denied"); q.Del("code") },
		"an error with a code": func(q url.Values) { q.Set("error", "server_error") },
		"another issuer":       func(q url.Values) { q.Set("iss", "https://evil.example") },
		"an empty issuer":      func(q url.Values) { q.Set("iss", "") },
		"no code":              func(q url.Values) { q.Del("code") },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := working()
			q := answer()
			change(q)
			if who, err := verify(t.Context(), f, q); err == nil {
				t.Errorf("accepted: %+v", who)
			}
			if len(f.asked) != 0 {
				t.Error("asked Discord about it")
			}
		})
	}

	// Discord names itself in every answer; one that doesn't is still tied to the flow by its code.
	q := answer()
	q.Del("iss")
	if _, err := verify(t.Context(), working(), q); err != nil {
		t.Errorf("without an issuer: %v", err)
	}
}

func TestVerifyNeedsDiscordsWord(t *testing.T) {
	cases := map[string]func(f *fakeDiscord){
		"a code it doesn't know": func(f *fakeDiscord) { f.token = reply{status: 400, body: `{"error":"invalid_grant"}`} },
		"a page of HTML":         func(f *fakeDiscord) { f.token = reply{status: 403, body: "<html>" + strings.Repeat("x", 5000)} },
		"a token redirect":       func(f *fakeDiscord) { f.token.status = http.StatusTemporaryRedirect },
		"no token":               func(f *fakeDiscord) { f.token.body = `{}` },
		"no connection":          func(f *fakeDiscord) { f.token = reply{err: errors.New("connection refused")} },
		"a token it rejects":     func(f *fakeDiscord) { f.user = reply{status: 401, body: `{"message":"401: Unauthorized"}`} },
		"a person redirect":      func(f *fakeDiscord) { f.user.status = http.StatusFound },
		"a lost connection":      func(f *fakeDiscord) { f.user = reply{err: errors.New("connection reset")} },
		"broken JSON":            func(f *fakeDiscord) { f.user.body = `{"id":` },
		"an endless answer":      func(f *fakeDiscord) { f.user.body = userAnswer + strings.Repeat(" ", 70<<10) },
		"no id":                  func(f *fakeDiscord) { f.user.body = `{"username":"robin.cs"}` },
		"an id that isn't one":   func(f *fakeDiscord) { f.user.body = `{"id":"robin","username":"robin.cs"}` },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := working()
			change(f)
			who, err := verify(t.Context(), f, answer())
			if err == nil {
				t.Fatalf("accepted: %+v", who)
			}
			for _, private := range []string{secret, "the-token", verifier} {
				if strings.Contains(err.Error(), private) {
					t.Errorf("the error shows %q: %v", private, err)
				}
			}
			if len(err.Error()) > 400 {
				t.Errorf("an error of %d characters for the log", len(err.Error()))
			}
		})
	}
}

func TestVerifyGivesUpWithTheRequest(t *testing.T) {
	for name, f := range map[string]*fakeDiscord{
		"token":  {token: reply{wait: true}},
		"person": {token: reply{body: tokenAnswer}, user: reply{wait: true}},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
			defer cancel()
			if _, err := verify(ctx, f, answer()); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("error %v, want the deadline", err)
			}
		})
	}
}
