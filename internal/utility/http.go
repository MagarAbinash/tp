package utils

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

func ParseIntParam(c *fiber.Ctx, param string) (int, error) {
	idParam := c.Params(param)
	id, err := strconv.Atoi(idParam)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid %s parameter", param)
	}
	return id, nil
}

func ParseInt64Param(c *fiber.Ctx, param string) (int64, error) {
	idParam := c.Params(param)
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid %s parameter", param)
	}
	return id, nil
}

func ParseStringParam(c *fiber.Ctx, param string, allowEmpty bool) (string, error) {
	value := c.Params(param)
	if !allowEmpty && value == "" {
		return "", fmt.Errorf("missing or empty %s parameter", param)
	}
	return value, nil
}

func QueryBoolPtr(c *fiber.Ctx, key string) *bool {
	var res bool
	value := c.Query(key)

	// if empty, return false
	if value == "" {
		return nil
	}

	// normalize to lowercase
	value = strings.ToLower(value)

	// check common truthy values
	if value == "1" || value == "true" || value == "yes" {
		res = true
	}

	// everything else is false
	return &res
}

func GetLimitAndOffset(c *fiber.Ctx) (int, int, error) {
	// Get query strings with defaults
	limitStr := c.Query("limit", "10")
	offsetStr := c.Query("offset", "0")

	// Parse limit
	var limitInt int
	if limitStr == "" {
		limitInt = 10
	} else {
		l, err := strconv.Atoi(limitStr)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid limit parameter: %w", err)
		}
		limitInt = l
	}

	// Parse offset
	var offsetInt int
	if offsetStr == "" {
		offsetInt = 0
	} else {
		o, err := strconv.Atoi(offsetStr)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid offset parameter: %w", err)
		}
		offsetInt = o
	}

	// Clamp values
	if limitInt > 100 {
		limitInt = 100
	} else if limitInt < 1 {
		limitInt = 1
	}

	if offsetInt < 0 {
		offsetInt = 0
	}

	return limitInt, offsetInt, nil
}

func GetLimitAndOffsetPointer(c *fiber.Ctx) (*int, *int, error) {
	// Get query strings
	limitStr := c.Query("limit", "")
	offsetStr := c.Query("offset", "")

	var limitInt, offsetInt int
	var limitPtr, offsetPtr *int

	// Parse limit if provided
	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid limit parameter: %w", err)
		}
		// Clamp limit
		if l > 100 {
			l = 100
		} else if l < 1 {
			l = 1
		}
		limitInt = l
		limitPtr = &limitInt
	}

	// Parse offset if provided
	if offsetStr != "" {
		o, err := strconv.Atoi(offsetStr)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid offset parameter: %w", err)
		}
		if o < 0 {
			o = 0
		}
		offsetInt = o
		offsetPtr = &offsetInt
	}

	return limitPtr, offsetPtr, nil
}

func QueryStringPtr(c *fiber.Ctx, key string) *string {
	val := c.Query(key)
	if val == "" {
		return nil
	}
	return &val
}

func QueryIntPtr(c *fiber.Ctx, key string) *int {
	val := c.Query(key)
	if val == "" {
		return nil
	}

	i, err := strconv.Atoi(val)
	if err != nil {
		return nil
	}

	return &i
}

func QueryTimePtrISO(c *fiber.Ctx, key string) *time.Time {
	val := c.Query(key)
	if val == "" {
		return nil
	}

	t, err := time.Parse(time.RFC3339, val)
	if err != nil {
		return nil
	}

	return &t
}

// Error Handlers for different kinds of errors
func PathParamError(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"error": fmt.Sprintf("Path params Error: %s", err.Error()),
	})
}

func PathQueryError(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"error": fmt.Sprintf("Path query Error: %s", err.Error()),
	})
}

func VertexError(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"error": fmt.Sprintf("Vertex Error: %s", err.Error()),
	})
}

func ValidationError(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
		"error": fmt.Sprintf("Validation Error: %s", err.Error()),
	})
}

func BodyParserError(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
		"error": fmt.Sprintf("BodyParser Error: %s", err.Error()),
	})
}

func DBError(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"error": fmt.Sprintf("DB Error: %s", err.Error()),
	})
}
