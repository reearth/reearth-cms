package app

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func Ping() echo.HandlerFunc {
	return func(c *echo.Context) error {
		return c.JSON(http.StatusOK, "pong")
	}
}
