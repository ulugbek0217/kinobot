package api

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/ulugbek0217/kinobot/internal/app"
)

type Server struct {
	app       *app.App
	router    *echo.Echo
	port      string
	jwtSecret string
}

// NewServer creates a new server instance
func NewServer(app *app.App, port, jwtSecret string) *Server {
	e := echo.New()
	// Make the zerolog default logger of echo
	logger := app.Logger
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:    true,
		LogStatus: true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			logger.Info().
				Str("URI", v.URI).
				Int("status", v.Status).
				Msg("request")

			return nil
		},
	}))
	return &Server{
		app:       app,
		router:    e,
		port:      port,
		jwtSecret: jwtSecret,
	}
}

func (s *Server) Start() error {
	s.setupRoutes()
	return s.router.Start(s.port)
}

func (s *Server) Stop() error {
	return s.Stop()
}
