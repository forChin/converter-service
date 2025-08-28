package middleware

import (
	"github.com/gofiber/fiber/v2"
)

// ErrorHandler returns Fiber middleware that ensures all errors return JSON {"error":"..."}
func ErrorHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if err := c.Next(); err != nil {
			// If it's a *fiber.Error use its code, otherwise 500
			if fe, ok := err.(*fiber.Error); ok {
				return c.Status(fe.Code).JSON(fiber.Map{"error": fe.Message})
			}
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return nil
	}
}
