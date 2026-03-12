package middleware

import (
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt"
)

var (
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))
	env       = os.Getenv("APP_ENV")
)

func claimToken(tokenStr string, c *fiber.Ctx) error {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fiber.NewError(fiber.StatusUnauthorized, "unexpected signing method")
		}
		return jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return fiber.NewError(fiber.StatusUnauthorized, "invalid or expired token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "invalid token claims")
	}

	// Normalize user_id → int64
	if uid, ok := claims["user_id"].(float64); ok {
		c.Locals("user_id", int64(uid))
	}

	// Roles can stay as-is (likely []interface{} or string)
	c.Locals("roles", claims["roles"])
	return nil
}

func WebSocketAuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if env == "local" {
			return c.Next()
		}
		tokenStr := c.Query("token")
		if tokenStr == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "missing token query parameter")
		}

		if err := claimToken(tokenStr, c); err != nil {
			return err
		}

		return c.Next()
	}
}

func APIAuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if env == "local" {
			return c.Next()
		}
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return fiber.NewError(fiber.StatusUnauthorized, "Missing or invalid Authorization header")
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		if err := claimToken(tokenStr, c); err != nil {
			return err
		}

		return c.Next()
	}
}
