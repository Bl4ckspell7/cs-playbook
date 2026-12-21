package httpapi

import (
	"net/http"
	"time"
)

// The cookies' names without the __Host- prefix, which only a secure cookie may carry.
const (
	sessionCookie = "csp_session"
	signInCookie  = "csp_signin"
)

// Cookies sets and reads the session and sign-in cookies. Over HTTPS they are __Host- cookies:
// Secure, for this host only and the whole site. Plain HTTP is for development, where a browser
// would drop a Secure cookie on any host but localhost; the cookies then lose Secure and the prefix.
type Cookies struct{ secure bool }

// NewCookies returns the cookies for a site served over HTTPS (secure) or plain HTTP.
func NewCookies(secure bool) Cookies { return Cookies{secure: secure} }

func (c Cookies) name(base string) string {
	if c.secure {
		return "__Host-" + base
	}
	return base
}

// set returns a cookie that lives until expires. HttpOnly keeps it from scripts; SameSite=Lax keeps
// it off other sites' requests, except a top-level GET, which a provider's redirect back is.
func (c Cookies) set(base, value string, expires time.Time) *http.Cookie {
	// Secure is off only over plain HTTP, in development, where a browser would drop the cookie.
	return &http.Cookie{ //nolint:gosec // see above
		Name:     c.name(base),
		Value:    value,
		Path:     "/",
		MaxAge:   max(1, int(time.Until(expires).Seconds())),
		Secure:   c.secure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

func (c Cookies) clear(base string) *http.Cookie {
	ck := c.set(base, "", time.Time{}) //nolint:gosec // the same attributes as set
	ck.MaxAge = -1                     // Max-Age=0: the browser deletes it
	return ck
}

func (c Cookies) read(r *http.Request, base string) string {
	ck, err := r.Cookie(c.name(base))
	if err != nil {
		return ""
	}
	return ck.Value
}

func setCookies(w http.ResponseWriter, cookies []*http.Cookie) {
	for _, ck := range cookies {
		http.SetCookie(w, ck)
	}
}
