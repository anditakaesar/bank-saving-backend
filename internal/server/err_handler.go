package server

import (
	"errors"
	"fmt"
	"net/http"

	"anditakaesar.com/bank-saving-system/internal/http/dto"
	"anditakaesar.com/bank-saving-system/internal/xlog"

	"github.com/labstack/echo/v4"
)

func GlobalErrorHandler(err error, c echo.Context) {
	var status int
	var msg string

	var he *echo.HTTPError
	if errors.As(err, &he) {
		status = he.Code
		msg = fmt.Sprintf("%v", he.Message)
	} else {
		status = http.StatusInternalServerError
		msg = "internal server error"
	}

	xlog.Logger.Error("HTTP request error",
		"method", c.Request().Method,
		"path", c.Request().URL.Path,
		"status", status,
		"error", err,
	)

	if !c.Response().Committed {
		c.JSON(status, dto.ApiResponse[any]{
			Message: msg,
		})
	}
}
