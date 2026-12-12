// Package httperror writes the wire envelope for every failed request.
package httperror

import (
	"github.com/gofiber/fiber/v3"
)

// Problem is the machine-readable half of an error response.
type Problem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

type Envelope struct {
	Error Problem `json:"error"`
}

func Write(c fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(Envelope{Error: Problem{Code: code, Message: message}})
}
