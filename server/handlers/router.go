package handlers

import (
	"github.com/bytemare/opaque"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func Router(opaqueServer *opaque.Server) *echo.Echo {
	e := echo.New()

	e.Use(ExtendContext)
	e.Use(middleware.RequestID())
	e.Use(middleware.RequestLogger())

	registrations := RegistrationController(opaqueServer)
	e.POST("/registrations/start", registrations.Start)

	return e
}
