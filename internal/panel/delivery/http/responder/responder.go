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
						Code:    errorCode(echoErr.Code),
					},
				)
			}

			httpErr := pkggrpc.Map(err)

			return c.JSON(
				httpErr.Status,
				response.Response[struct{}]{
					Message: httpErr.Message,
					Code:    errorCode(httpErr.Status),
				},
			)
		}

		return c.JSON(
			http.StatusOK,
			response.OK("", data),
		)
	}
}

func errorCode(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "VALIDATION"
	case http.StatusConflict, http.StatusPreconditionFailed:
		return "CONFLICT"
	case http.StatusUnauthorized:
		return "UNAUTHORIZED"
	case http.StatusForbidden:
		return "FORBIDDEN"
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return "SERVICE_UNAVAILABLE"
	default:
		return "INTERNAL"
	}
}
