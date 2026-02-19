package utils

import (
	"github.com/gofiber/fiber/v2"
)

// Response represents the standard API response format
type Response struct {
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"error,omitempty"`
}

// SendSuccess sends a successful response
func SendSuccess(c *fiber.Ctx, statusCode int, message string, data interface{}) error {
	return c.Status(statusCode).JSON(Response{
		Data: data,
	})
}

// SendError sends an error response
func SendError(c *fiber.Ctx, statusCode int, message string, err error) error {
	errorDetail := ""
	if err != nil {
		errorDetail = err.Error()
	}
	return c.Status(statusCode).JSON(Response{
		Error: errorDetail,
	})
}

// ParseBody parses the request body into the provided struct
func ParseBody(c *fiber.Ctx, out interface{}) error {
	if err := c.BodyParser(out); err != nil {
		return err
	}
	return nil
}
