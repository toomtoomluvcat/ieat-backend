package v1

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"ieat-backend/internal/entity"
	"ieat-backend/internal/platform/session"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/oauth2"
)

type fakeUsers struct{ users []entity.Users }

func (f *fakeUsers) GetUser(_ context.Context, id uint) (entity.Users, error) {
	if id == 0 || int(id) > len(f.users) {
		return entity.Users{}, entity.ErrUserNotFound
	}
	return f.users[id-1], nil
}

func (f *fakeUsers) LoginByEmail(_ context.Context, email string) (entity.Users, error) {
	u := entity.Users{Email: email}
	u.ID = uint(len(f.users) + 1)
	f.users = append(f.users, u)
	return u, nil
}

// newTestApp ต่อ controller เข้ากับ Google ปลอม
func newTestApp(t *testing.T, verified bool) (*fiber.App, *fakeUsers) {
	t.Helper()
	google := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/token":
			if r.FormValue("code") != "good-code" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = io.WriteString(w, `{"access_token":"google-token","token_type":"Bearer"}`)
		case "/userinfo":
			if r.Header.Get("Authorization") != "Bearer google-token" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(googleUser{Email: "me@example.com", EmailVerified: verified})
		}
	}))
	t.Cleanup(google.Close)

	users := &fakeUsers{}
	c := &authController{
		oauth: &oauth2.Config{
			ClientID: "id", ClientSecret: "secret", RedirectURL: "http://localhost:8080/v1/auth/google/callback",
			Endpoint: oauth2.Endpoint{AuthURL: google.URL + "/auth", TokenURL: google.URL + "/token"},
		},
		user: users, sessions: session.New("test-secret"),
		frontendURL: "http://localhost:3000", userInfoURL: google.URL + "/userinfo",
	}
	app := fiber.New()
	c.register(app.Group("/v1"))
	return app, users
}

func do(t *testing.T, app *fiber.App, method, path string, cookies ...*http.Cookie) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func cookie(res *http.Response, name string) *http.Cookie {
	for _, c := range res.Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestLoginFlow(t *testing.T) {
	app, _ := newTestApp(t, true)

	res := do(t, app, "GET", "/v1/auth/google/login")
	state := cookie(res, stateCookie)
	loc, _ := url.Parse(res.Header.Get("Location"))
	if res.StatusCode != 302 || state == nil || loc.Query().Get("state") != state.Value {
		t.Fatalf("login: status %d, location %s", res.StatusCode, loc)
	}

	res = do(t, app, "GET", "/v1/auth/google/callback?code=good-code&state="+state.Value, state)
	sess := cookie(res, sessionCookie)
	if got := res.Header.Get("Location"); got != "http://localhost:3000/#login" || sess == nil {
		t.Fatalf("callback: location %s, session %v", got, sess)
	}
	if !sess.HttpOnly || sess.Path != "/" || sess.SameSite != http.SameSiteLaxMode {
		t.Errorf("session cookie flags: %+v", sess)
	}

	res = do(t, app, "GET", "/v1/auth/me", sess)
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || !strings.Contains(string(body), `"email":"me@example.com"`) {
		t.Fatalf("me: %d %s", res.StatusCode, body)
	}

	res = do(t, app, "POST", "/v1/auth/logout", sess)
	if c := cookie(res, sessionCookie); res.StatusCode != 204 || c == nil || c.Value != "" {
		t.Fatalf("logout: %d %v", res.StatusCode, c)
	}
}

func TestMeWithoutValidSession(t *testing.T) {
	app, _ := newTestApp(t, true)
	if res := do(t, app, "GET", "/v1/auth/me"); res.StatusCode != 401 {
		t.Errorf("no cookie: %d", res.StatusCode)
	}
	if res := do(t, app, "GET", "/v1/auth/me", &http.Cookie{Name: sessionCookie, Value: "fake.token"}); res.StatusCode != 401 {
		t.Errorf("fake cookie: %d", res.StatusCode)
	}
}

func TestCallbackFailures(t *testing.T) {
	state := &http.Cookie{Name: stateCookie, Value: "s1"}
	tests := []struct {
		name, query, want string
		verified          bool
		cookies           []*http.Cookie
	}{
		{"no state cookie", "code=good-code&state=s1", "invalid_state", true, nil},
		{"wrong state", "code=good-code&state=other", "invalid_state", true, []*http.Cookie{state}},
		{"user cancelled", "error=access_denied&state=s1", "access_denied", true, []*http.Cookie{state}},
		{"bad code", "code=bad&state=s1", "login_failed", true, []*http.Cookie{state}},
		{"unverified email", "code=good-code&state=s1", "login_failed", false, []*http.Cookie{state}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, users := newTestApp(t, tt.verified)
			res := do(t, app, "GET", "/v1/auth/google/callback?"+tt.query, tt.cookies...)
			if got := res.Header.Get("Location"); got != "http://localhost:3000/?error="+tt.want {
				t.Errorf("location = %s, want error %s", got, tt.want)
			}
			if cookie(res, sessionCookie) != nil || len(users.users) != 0 {
				t.Error("failed login must not create a session or user")
			}
		})
	}
}
