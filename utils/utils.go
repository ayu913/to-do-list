package utils

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

// WriteJSON sends a JSON response with the specified status code.
func WriteJSON(c *fiber.Ctx, statusCode int, data interface{}) error {
	return c.Status(statusCode).JSON(data)
}

// WriteError sends an error response in JSON format.
func WriteError(c *fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(map[string]string{"error": message})
}

// GetContextTimeout returns the context timeout duration.
func GetContextTimeout() time.Duration {
	return time.Second * 5
}

// GetQuery retrieves a query parameter from the request.
func GetQuery(c *fiber.Ctx, key string) string {
	return c.Query(key)
}

// IsIncludeCompleted checks if include_completed query param is true.
func IsIncludeCompleted(c *fiber.Ctx) bool {
	return c.Query("include_completed") == "true"
}
