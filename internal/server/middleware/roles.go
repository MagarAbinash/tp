package middleware

import (
	"os"

	"github.com/gofiber/fiber/v2"
)

func RoleMiddleware(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if os.Getenv("APP_ENV") == "local" {
			return c.Next()
		}
		roles, ok := c.Locals("roles").([]interface{})
		if !ok {
			return fiber.NewError(fiber.StatusForbidden, "roles not found in token")
		}

		for _, allowed := range allowedRoles {
			for _, role := range roles {
				if roleStr, ok := role.(string); ok && roleStr == allowed {
					return c.Next()
				}
			}
		}

		return fiber.NewError(fiber.StatusForbidden, "insufficient permissions")
	}
}
