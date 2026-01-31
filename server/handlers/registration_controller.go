package handlers

import (
	"io"

	"github.com/labstack/echo/v5"
)

type registrationController struct{}

func (cc *registrationController) Start(c *echo.Context) error {
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return err
	}

	return nil
}
