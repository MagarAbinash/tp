package middleware

import (
	"os"

	"github.com/gofiber/fiber/v2"
)

var expectedSecret = os.Getenv("SERVER_API_KEY")

func InternalOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		providedSecret := c.Get("X-Internal-Secret")

		if expectedSecret == "" || providedSecret != expectedSecret {
			return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized: Internal access only")
		}

		return c.Next()
	}
}
