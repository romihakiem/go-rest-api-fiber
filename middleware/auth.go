package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"go-rest-api-fiber/utils"
)

const (
	ContextUserID = "user_id"
	ContextRole   = "role"
)

// AuthMiddleware bertipe fiber.Handler biasa, dipasang langsung sebagai
// handler tambahan di route: items.Post("/", middleware.AuthMiddleware, itemHandler.Create)
func AuthMiddleware(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return utils.Fail(c, fiber.StatusUnauthorized, "Authorization header is required")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return utils.Fail(c, fiber.StatusUnauthorized, "Invalid authorization header format")
	}

	claims, err := utils.ParseToken(parts[1])
	if err != nil {
		return utils.Fail(c, fiber.StatusUnauthorized, "Invalid or expired token")
	}

	// c.Locals menyimpan data per-request (pengganti context.WithValue di net/http)
	c.Locals(ContextUserID, claims.UserID)
	c.Locals(ContextRole, claims.Role)

	return c.Next()
}

// AdminOnly hanya boleh dipasang SETELAH AuthMiddleware pada chain yang sama.
func AdminOnly(c *fiber.Ctx) error {
	if GetRole(c) != "admin" {
		return utils.Fail(c, fiber.StatusForbidden, "Admin access required")
	}
	return c.Next()
}

func GetUserID(c *fiber.Ctx) uint {
	id, _ := c.Locals(ContextUserID).(uint)
	return id
}

func GetRole(c *fiber.Ctx) string {
	role, _ := c.Locals(ContextRole).(string)
	return role
}
