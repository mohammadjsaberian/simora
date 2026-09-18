package business

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"simora/internal/panel/param"
)

func (h *Handler) GetProfile(c echo.Context) (any, error) {
	return h.businessClient.GetBusinessProfile(c.Request().Context())
}

func (h *Handler) CompleteSetup(c echo.Context) (any, error) {
	var req param.CompleteBusinessSetupRequest
	if err := c.Bind(&req); err != nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	return h.businessClient.CompleteBusinessSetup(c.Request().Context(), req)
}
