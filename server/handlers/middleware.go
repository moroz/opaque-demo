package handlers

import (
	"github.com/labstack/echo/v5"
	"github.com/moroz/opaque-demo/types"
)

func ExtendContext(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Set("context", &types.AppContext{})
		return next(c)
	}
}
