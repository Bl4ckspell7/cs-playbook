package httpapi

import (
	"net/http"
	"net/url"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
)

// CallbackPattern is where providers send the browser back; mount Callback at it.
const CallbackPattern = "GET /auth/{provider}/callback"

// problems name, for the sign-in page, why a sign-in ended there.
var problems = map[app.Outcome]string{
	app.NoAccount:  "no-account",
	app.InviteGone: "invite",
	app.Expired:    "expired",
	app.Failed:     "failed",
}

// Callback finishes a sign-in: it signs in and goes back where the person came from, sends a new
// person with an invite on to the sign-up form, or shows the sign-in page with the problem.
func (h *Handlers) Callback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	done, err := h.svc.CompleteSignIn(ctx, app.CompleteSignIn{
		Provider:    r.PathValue("provider"),
		CookieState: h.cookies.read(r, signInCookie),
		Query:       r.URL.Query(),
		OldSession:  h.cookies.read(r, sessionCookie),
	})
	if err != nil {
		h.logger.ErrorContext(ctx, "sign-in callback failed", "err", err, "request_id", httpx.RequestIDFrom(ctx))
		done = app.Completed{Outcome: app.Failed}
	}

	var to string
	switch done.Outcome {
	case app.SignedIn:
		http.SetCookie(w, h.cookies.set(sessionCookie, done.Session.Token, done.Session.ExpiresAt))
		http.SetCookie(w, h.cookies.clear(signInCookie))
		to = done.ReturnTo
	case app.NeedsSignUp:
		// The same state, now good for the time the sign-up form gets.
		http.SetCookie(w, h.cookies.set(signInCookie, h.cookies.read(r, signInCookie), done.SignUpExpiresAt))
		to = "/sign-up"
	default:
		http.SetCookie(w, h.cookies.clear(signInCookie))
		back := done.ReturnTo
		if back == "" {
			back = "/"
		}
		to = "/sign-in?" + url.Values{"problem": {problems[done.Outcome]}, "returnTo": {back}}.Encode()
	}
	hd := w.Header()
	hd.Set("Cache-Control", "no-store")
	// The callback's URL carries the state and the provider's answer: keep it out of Referer headers.
	hd.Set("Referrer-Policy", "no-referrer")
	hd.Set("Location", to)
	w.WriteHeader(http.StatusSeeOther)
}
