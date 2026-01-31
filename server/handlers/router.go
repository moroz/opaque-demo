package handlers

import "github.com/labstack/echo/v5"

func Router() *echo.Echo {
	e := echo.New()

	e.Use(ExtendContext)

	return e
}
