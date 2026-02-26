package api

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func (s *Server) hello(c *echo.Context) error {
	return c.String(http.StatusOK, "Hello!")
}
