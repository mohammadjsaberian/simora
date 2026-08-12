package responder

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	pkggrpc "simora/pkg/grpc"
	"simora/pkg/response"
)

type HandlerFunc func(c echo.Context) (any, error)

func Wrap(handler HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {

		data, err := handler(c)
		if err != nil {
			var echoErr *echo.HTTPError
			if errors.As(err, &echoErr) {
				message, ok := echoErr.Message.(string)
				if !ok {
					message = http.StatusText(echoErr.Code)
				}

				return c.JSON(
					echoErr.Code,
					response.Response[struct{}]{
						Message: message,
					},
				)
			}

			httpErr := pkggrpc.Map(err)

			return c.JSON(
				httpErr.Status,
				response.Response[struct{}]{
					Message: httpErr.Message,
				},
			)
		}

		return c.JSON(
			http.StatusOK,
			response.OK("", data),
		)
	}
}
