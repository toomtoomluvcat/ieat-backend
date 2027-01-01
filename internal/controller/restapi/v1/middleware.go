package v1

import (
	"ieat-backend/internal/platform/session"

	"github.com/gofiber/fiber/v3"
)

const (
	sessionCookie = "ieat_session"
	userIDKey     = "userID"
)

// RequireAuth ใส่หน้า route ที่ต้อง login ก่อน ถ้าไม่ผ่านจะตอบ 401
// ใช้งาน: r.Get("/menus", RequireAuth(sessions), c.list) แล้วอ่านผู้ใช้ด้วย currentUserID(c)
func RequireAuth(s *session.Manager) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := s.Verify(c.Cookies(sessionCookie))
		if err != nil {
			return errorResponse(c, fiber.StatusUnauthorized, "unauthorized")
		}
		c.Locals(userIDKey, id)
		return c.Next()
	}
}

// currentUserID ใช้ได้เฉพาะใน route ที่ผ่าน RequireAuth แล้ว
func currentUserID(c fiber.Ctx) uint {
	id, _ := c.Locals(userIDKey).(uint)
	return id
}
