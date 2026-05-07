package utils

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

type Pagination struct {
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
}

func SuccessResponse(c fiber.Ctx, status int, message string, data interface{}) error {
	if err := c.Status(status).JSON(Response{
		Success: true,
		Message: message,
		Data:    data,
	}); err != nil {
		return fmt.Errorf("failed to send success response: %w", err)
	}
	return nil
}

func SuccessWithPagination(c fiber.Ctx, status int, message string, data interface{}, meta Pagination) error {
	if err := c.Status(status).JSON(Response{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	}); err != nil {
		return fmt.Errorf("failed to send paginated response: %w", err)
	}
	return nil
}

func ErrorResponse(c fiber.Ctx, status int, message string, err interface{}) error {
	Log.Error().
		Int("status", status).
		Interface("error", err).
		Str("method", c.Method()).
		Str("path", c.Path()).
		Msg(message)

	if err := c.Status(status).JSON(Response{
		Success: false,
		Message: message,
		Data:    err,
	}); err != nil {
		return fmt.Errorf("failed to send error response: %w", err)
	}
	return nil
}
