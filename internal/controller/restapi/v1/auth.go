package v1

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"ieat-backend/internal/entity"
	"ieat-backend/internal/platform/session"
	"ieat-backend/internal/usecase"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/oauth2"
)

const (
	stateCookie       = "oauth_state"
	googleUserInfoURL = "https://openidconnect.googleapis.com/v1/userinfo"
)

type authController struct {
	oauth       *oauth2.Config
	user        usecase.Users
	sessions    *session.Manager
	frontendURL string
	userInfoURL string // แยกเป็น field เพื่อให้ test ชี้ไป Google ปลอมได้
}

type googleUser struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
}

func NewAuthRoutes(r fiber.Router, o *oauth2.Config, u usecase.Users, s *session.Manager, frontendURL string) {
	c := &authController{
		oauth: o, user: u, sessions: s,
		frontendURL: frontendURL, userInfoURL: googleUserInfoURL,
	}
	c.register(r)
}

func (a *authController) register(r fiber.Router) {
	r.Get("/auth/google/login", a.login)
	r.Get("/auth/google/callback", a.callback)
	r.Get("/auth/me", RequireAuth(a.sessions), a.me)
	r.Post("/auth/logout", a.logout)
}

// login godoc
// @Summary      Start Google login
// @Description  Open directly in a browser. Redirects to the Google sign-in page
// @Tags         auth
// @Success      302
// @Router       /v1/auth/google/login [get]
func (a *authController) login(c fiber.Ctx) error {
	state := rand.Text()
	a.setCookie(c, stateCookie, state, 10*time.Minute)
	return c.Redirect().Status(fiber.StatusFound).To(a.oauth.AuthCodeURL(state))
}

// callback godoc
// @Summary      Handle the Google login callback
// @Description  Called by Google. On success, sets the session cookie and redirects back to the frontend
// @Tags         auth
// @Param        state  query  string  true   "State value from the login step"
// @Param        code   query  string  false  "Authorization code from Google"
// @Param        error  query  string  false  "Error from Google"
// @Success      302
// @Router       /v1/auth/google/callback [get]
func (a *authController) callback(c fiber.Ctx) error {
	// 1. state ต้องตรงกับ cookie และใช้ได้ครั้งเดียว
	state := c.Cookies(stateCookie)
	valid := state != "" && state == c.Query("state")
	a.clearCookie(c, stateCookie)
	if !valid {
		return a.fail(c, "invalid_state", nil)
	}
	if e := c.Query("error"); e == "access_denied" {
		return a.fail(c, "access_denied", nil)
	} else if e != "" {
		return a.fail(c, "login_failed", fmt.Errorf("google returned error %q", e))
	}

	ctx, cancel := context.WithTimeout(c.Context(), 8*time.Second)
	defer cancel()

	// 2. แลก code เป็น token แล้วถาม Google ว่าเป็นใคร
	g, err := a.fetchGoogleUser(ctx, c.Query("code"))
	if err != nil {
		return a.fail(c, "login_failed", err)
	}

	// 3. หา user จาก email ถ้ายังไม่มีให้สร้างใหม่
	u, err := a.user.LoginByEmail(ctx, g.Email)
	if err != nil {
		return a.fail(c, "login_failed", err)
	}

	// 4. ออก session ของเราเอง ไม่ต้องเก็บ token ของ Google
	a.setCookie(c, sessionCookie, a.sessions.Create(u.ID), session.TTL)
	return c.Redirect().Status(fiber.StatusFound).To(a.frontendURL + "/#login")
}

// me godoc
// @Summary      Get the signed-in user
// @Tags         auth
// @Produce      json
// @Success      200  {object}  userResponse
// @Failure      401  {object}  errorBody
// @Failure      500  {object}  errorBody
// @Router       /v1/auth/me [get]
func (a *authController) me(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 3*time.Second)
	defer cancel()

	u, err := a.user.GetUser(ctx, currentUserID(c))
	if errors.Is(err, entity.ErrUserNotFound) { // user ถูกลบหลัง login
		return errorResponse(c, fiber.StatusUnauthorized, "unauthorized")
	}
	if err != nil {
		log.Println("auth me:", err)
		return errorResponse(c, fiber.StatusInternalServerError, "internal server error")
	}
	return c.JSON(userResponse{ID: u.ID, Email: u.Email})
}

// logout godoc
// @Summary      Log out
// @Tags         auth
// @Success      204
// @Router       /v1/auth/logout [post]
func (a *authController) logout(c fiber.Ctx) error {
	a.clearCookie(c, sessionCookie)
	return c.SendStatus(fiber.StatusNoContent)
}

func (a *authController) fetchGoogleUser(ctx context.Context, code string) (googleUser, error) {
	token, err := a.oauth.Exchange(ctx, code)
	if err != nil {
		return googleUser{}, fmt.Errorf("exchange code: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.userInfoURL, nil)
	if err != nil {
		return googleUser{}, err
	}
	res, err := a.oauth.Client(ctx, token).Do(req)
	if err != nil {
		return googleUser{}, fmt.Errorf("get userinfo: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return googleUser{}, fmt.Errorf("get userinfo: status %d", res.StatusCode)
	}

	var g googleUser
	if err := json.NewDecoder(res.Body).Decode(&g); err != nil {
		return googleUser{}, fmt.Errorf("decode userinfo: %w", err)
	}
	if g.Email == "" || !g.EmailVerified {
		return googleUser{}, errors.New("google email is missing or not verified")
	}
	return g, nil
}

// fail ส่งแค่ code สั้น ๆ ให้หน้าเว็บ รายละเอียดจริงเก็บไว้ใน log
func (a *authController) fail(c fiber.Ctx, code string, err error) error {
	if err != nil {
		log.Println("google login:", err)
	}
	return c.Redirect().Status(fiber.StatusFound).To(a.frontendURL + "/?error=" + code)
}

func (a *authController) setCookie(c fiber.Ctx, name, value string, ttl time.Duration) {
	c.Cookie(&fiber.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		Expires:  time.Now().Add(ttl),
		HTTPOnly: true, // JavaScript อ่านไม่ได้
		SameSite: fiber.CookieSameSiteLaxMode,
		Secure:   strings.HasPrefix(a.oauth.RedirectURL, "https://"), // production ส่งผ่าน HTTPS เท่านั้น
	})
}

func (a *authController) clearCookie(c fiber.Ctx, name string) {
	a.setCookie(c, name, "", -time.Hour)
}
