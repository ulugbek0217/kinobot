package api

import (
	"fmt"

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
		LogURI:      true,
		LogStatus:   true,
		LogLatency:  true,
		LogMethod:   true,
		LogRemoteIP: true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			status := colorStatus(v.Status)
			method := colorMethod(v.Method)
			latency := fmt.Sprintf("%13s", v.Latency.String()) // O'ngga tekislash
			ip := v.RemoteIP
			if v.Error != nil {
				logger.Error().
					Msgf("| [ECHO] | %s | %s | %s | %-7s %s",
						status,
						latency,
						ip,
						method,
						v.URI,
					)
			} else {
				logger.Info().
					Msgf("| [ECHO] | %s | %s | %s | %-7s %s",
						status,
						latency,
						ip,
						method,
						v.URI,
					)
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

// func (s *Server) Stop() error {
// 	return s.Stop()
// }
