package handlers

import (
	"io"

	"github.com/bytemare/opaque"
	"github.com/labstack/echo/v5"
)

type registrationController struct{}

func RegistrationController(op *opaque.Server) *registrationController {
	return &registrationController{}
}

func (cc *registrationController) Start(c *echo.Context) error {
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return err
	}
	_, err = c.Response().Write(body)

	return err
}
