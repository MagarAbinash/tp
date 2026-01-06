package middleware

import (
	"centroid-pricing/internal/database"
	utils "centroid-pricing/internal/utility"

	"github.com/gofiber/fiber/v2"
)

func RoleMiddleware(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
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

func SelfOnlyMiddleware(db database.Service, dbCheck bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUserID, ok := c.Locals("user_id").(int64)
		if !ok {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid client_id")
		}

		targetID, err := utils.ParseInt64Param(c, "client_id")
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "invalid client_id")
		}
		isSelf := authUserID == targetID
		if isSelf && !dbCheck {
			return c.Next()
		}

		// Optional DB ownership check
		if db != nil && dbCheck {
			// accountID, err := utils.ParseInt64Param(c, "account_id")
			// if err != nil {
			// 	return fiber.NewError(fiber.StatusForbidden, "access denied: not your resource")
			// }
			// exists := db.CheckAccountExists(authUserID, accountID)
			// if exists && isSelf {
			// 	return c.Next()
			// }
			return c.Next()
		}
		return fiber.NewError(fiber.StatusForbidden, "access denied: not your resource")
	}
}

func SelfOrAdminOrHigherMiddleware(db database.Service, dbCheck bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Extract user roles
		rolesIface := c.Locals("roles")
		roles, ok := rolesIface.([]interface{})
		if !ok {
			return fiber.NewError(fiber.StatusForbidden, "roles missing or invalid")
		}

		isAdmin := false
		for _, r := range roles {
			roleStr, ok := r.(string)
			if ok && (roleStr == "admin" || roleStr == "super admin") {
				isAdmin = true
				break
			}
		}

		// Extract IDs
		userIDInToken, ok := c.Locals("user_id").(int64)
		if !ok || userIDInToken == 0 {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid or missing user id")
		}

		resourceID, err := utils.ParseInt64Param(c, "client_id")
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid client_id")
		}

		// Admin and Self check
		isSelf := userIDInToken == resourceID
		if isAdmin || (isSelf && !dbCheck) {
			return c.Next()
		}

		// Optional DB ownership check
		if db != nil && dbCheck {
			// accountID, err := utils.ParseInt64Param(c, "account_id")
			// if err != nil {
			// 	return fiber.NewError(fiber.StatusInternalServerError, "access denied: must be admin or resource owner")
			// }
			// exists := db.CheckAccountExists(userIDInToken, accountID)
			// if exists {
			// 	return c.Next()
			// }
			return c.Next()
		}

		return fiber.NewError(fiber.StatusForbidden, "access denied: must be admin or resource owner")
	}
}
