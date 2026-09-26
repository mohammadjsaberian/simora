package product

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"simora/internal/panel/param"
	httphelper "simora/pkg/http"
)

func (h *Handler) Create(c echo.Context) (any, error) {
	var req param.CreateProductRequest
	if err := c.Bind(&req); err != nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	return h.businessClient.CreateProduct(c.Request().Context(), req)
}

func (h *Handler) Get(c echo.Context) (any, error) {
	id, err := httphelper.ParseUint(c.Param("id"))
	if err != nil {
		return nil, echo.NewHTTPError(400, "invalid id")
	}
	return h.businessClient.GetProduct(c.Request().Context(), id)
}

func (h *Handler) List(c echo.Context) (any, error) {
	return h.businessClient.ListProducts(c.Request().Context())
}

func (h *Handler) Update(c echo.Context) (any, error) {
	id, err := httphelper.ParseUint(c.Param("id"))
	if err != nil {
		return nil, echo.NewHTTPError(400, "invalid id")
	}
	var req param.UpdateProductRequest
	if err := c.Bind(&req); err != nil {
		return nil, echo.NewHTTPError(400, "invalid request")
	}
	return h.businessClient.UpdateProduct(c.Request().Context(), id, req)
}

func (h *Handler) Delete(c echo.Context) (any, error) {
	id, err := httphelper.ParseUint(c.Param("id"))
	if err != nil {
		return nil, echo.NewHTTPError(400, "invalid id")
	}
	if err := h.businessClient.DeleteProduct(c.Request().Context(), id); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}
