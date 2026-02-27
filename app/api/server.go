package api

import (
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/ulugbek0217/kinobot/app"
)

type Server struct {
	app       *app.App
	router    *echo.Echo
	port      string
	jwtSecret string
}

type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) Validate(i any) error {
	if err := cv.validator.Struct(i); err != nil {
		// Optionally, you could return the error to give each route more control over the status code
		return echo.ErrBadRequest.Wrap(err)
	}
	return nil
}

// NewServer creates a new server instance
func NewServer(app *app.App, port, jwtSecret string) *Server {
	e := echo.New()

	// Set validator/v10 as a echo validator
	e.Validator = &CustomValidator{
		validator: validator.New(),
	}

	// Make the zerolog default logger of echo
	logger := app.Logger
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:     true,
		LogStatus:  true,
		LogLatency: true,
		LogMethod:  true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			if v.Error != nil {
				logger.Error().
					Str("URI", v.URI).
					Int64("latency(ms)", v.Latency.Milliseconds()).
					Int("status", v.Status).
					Str("method", v.Method).
					Msg("request")
			} else {
				logger.Info().
					Str("URI", v.URI).
					Int64("latency(ms)", v.Latency.Milliseconds()).
					Int("status", v.Status).
					Str("method", v.Method).
					Msg("request")
			}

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
	s.app.Logger.Info().Msgf("Starting the server ")
	return s.router.Start(s.port)
}

func (s *Server) Stop() error {
	return s.Stop()
}
