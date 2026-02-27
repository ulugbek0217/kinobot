package api

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/ulugbek0217/kinobot/database/sqlc"
)

func (s *Server) hello(c *echo.Context) error {
	return c.String(http.StatusOK, "Hello!")
}

type listUsersRequest struct {
	Limit  int `query:"limit" validate:"min=1"`
	Offset int `query:"offset" validate:"min=0"`
}

func (s *Server) listUsers(c *echo.Context) error {
	req := &listUsersRequest{
		Limit:  20,
		Offset: 0,
	}
	if err := c.Bind(req); err != nil {
		s.app.Logger.Error().Msgf("error binding request: %v", err)
		return err
	}
	if err := c.Validate(req); err != nil {
		s.app.Logger.Error().Msgf("invalid request: %v", err)
		return err
	}
	arg := sqlc.ListUsersParams{
		LimitVal:  10,
		OffsetVal: 0,
	}
	users, err := s.app.Store.ListUsers(context.Background(), arg)
	if err != nil {
		s.app.Logger.Error().Msgf("error getting users list: %v", err)
		return c.String(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusOK, users)
}
