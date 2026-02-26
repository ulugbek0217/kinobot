package api

import "github.com/labstack/echo/v5/middleware"

// setupRoutes contains all routes with handlers
func (s *Server) setupRoutes() {
	router := s.router
	router.Use(middleware.Recover())

	router.Group("/api/v1/")
	router.GET("/", s.hello)
}
