package handlers

import (
	"github.com/labstack/echo/v4"
)

type Response struct {
	Success bool `json:"success"`
	Data    any  `json:"data,omitempty"`
	Error   any  `json:"error,omitempty"`
}

func WriteJSON(c echo.Context, status int, data any) error {
	return c.JSON(status, Response{Success: true, Data: data})
}

func WriteError(c echo.Context, status int, message string) error {
	return c.JSON(status, Response{
		Success: false,
		Error:   map[string]string{"message": message},
	})
}
