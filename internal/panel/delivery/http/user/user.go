package user

import (
	"errors"
	"net/http"
	"time"

	_ "simora/internal/panel/swagger"
	"github.com/labstack/echo/v4"

	"simora/internal/panel/param"
	helper "simora/pkg/http"
)

// @Security BearerAuth
// Register godoc
//
// @Summary Register new user and tenant
// @Description Create tenant and owner user
// @Tags User
// @Accept json
// @Produce json
//
// @Param request body param.RegisterRequest true "Register Request"
//
// @Success 201 {object} swagger.RegisterResponse
// @Failure 400 {object} swagger.ErrorResponse
// @Failure 500 {object} swagger.ErrorResponse
//
// @Router /api/v1/panel/users/register [post]
func (h *Handler) Register(
	c echo.Context,
) (any, error) {

	var req param.RegisterRequest

	if err := c.Bind(&req); err != nil {
		return nil, apiKeyBindError(err)
	}

	result, err := h.userClient.Register(
		c.Request().Context(),
		req,
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// Login godoc
//
// @Summary Login user
// @Description Login user and get tokens
// @Tags User
// @Accept json
// @Produce json
//
// @Param request body param.LoginRequest true "Login Request"
//
// @Success 200 {object} swagger.LoginResponse
// @Failure 400 {object} swagger.ErrorResponse
// @Failure 500 {object} swagger.ErrorResponse
//
// @Router /api/v1/panel/users/login [post]
func (h *Handler) Login(
	c echo.Context,
) (any, error) {

	var req param.LoginRequest

	if err := c.Bind(&req); err != nil {
		return nil, apiKeyBindError(err)
	}

	result, err := h.userClient.Login(
		c.Request().Context(),
		req,
	)

	if err != nil {
		return nil, err
	}

	return result, nil
}

// GetMe godoc
//
// @Summary Get current user
// @Description Get current authenticated user
// @Tags User
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} swagger.GetMeResponse
// @Failure 401 {object} swagger.ErrorResponse
// @Failure 500 {object} swagger.ErrorResponse
// @Router /api/v1/panel/users/me [get]
// GetMe godoc
//
// @Summary Get current user
// @Description Get current authenticated user
// @Tags User
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} swagger.GetMeResponse
// @Failure 401 {object} swagger.ErrorResponse
// @Failure 500 {object} swagger.ErrorResponse
// @Router /api/v1/panel/users/me [get]
func (h *Handler) GetMe(
	c echo.Context,
) (any, error) {

	return h.userClient.GetMe(
		c.Request().Context(),
	)
}

// RefreshToken godoc
//
// @Summary Refresh access token
// @Description Generate new access and refresh tokens using a valid refresh token
// @Tags User
// @Accept json
// @Produce json
//
// @Param request body param.RefreshRequest true "Refresh token request"
//
// @Success 200 {object} param.RefreshResponse
// @Failure 400 {object} swagger.ErrorResponse
// @Failure 401 {object} swagger.ErrorResponse
// @Failure 500 {object} swagger.ErrorResponse
//
// @Router /api/v1/panel/users/refresh [post]
func (h *Handler) Refresh(
	c echo.Context,
) (any, error) {

	req := new(param.RefreshRequest)

	if err := c.Bind(req); err != nil {
		return nil, echo.NewHTTPError(
			http.StatusBadRequest,
			err.Error(),
		)
	}

	if err := req.Validate(); err != nil {
		return nil, echo.NewHTTPError(
			http.StatusBadRequest,
			err.Error(),
		)
	}

	resp, err := h.userClient.Refresh(
		c.Request().Context(),
		req.RefreshToken,
	)
	if err != nil {
		return nil, echo.NewHTTPError(
			http.StatusUnauthorized,
			"invalid refresh token",
		)
	}

	return param.RefreshResponse{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
	}, nil
}

// CreateAPIKey godoc
//
// @Summary Create API Key
// @Description Create new API key
// @Tags APIKey
// @Security BearerAuth
// @Accept json
// @Produce json
//
// @Param request body param.CreateAPIKeyRequest true "Create API Key Request"
//
// @Success 201 {object} param.APIKeyResponse
// @Failure 400 {object} swagger.ErrorResponse
// @Failure 401 {object} swagger.ErrorResponse
//
// @Router /api/v1/panel/apikey/create [post]
func (h *Handler) CreateAPIKey(
	c echo.Context,
) (any, error) {

	var req param.CreateAPIKeyRequest

	if err := c.Bind(&req); err != nil {
		return nil, echo.NewHTTPError(
			http.StatusBadRequest,
			"invalid request",
		)
	}

	result, err := h.userClient.CreateAPIKey(
		c.Request().Context(),
		req,
	)

	if err != nil {
		return nil, err
	}

	return result, nil
}

// ListAPIKeys godoc
//
// @Summary List API Keys
// @Description Get tenant API keys
// @Tags APIKey
// @Security BearerAuth
// @Produce json
//
// @Success 200 {array} param.APIKeyItem
//
// @Router /api/v1/panel/apikey/list [get]
func (h *Handler) ListAPIKeys(
	c echo.Context,
) (any, error) {

	result, err := h.userClient.ListAPIKeys(
		c.Request().Context(),
	)

	if err != nil {
		return nil, err
	}

	return result, nil
}

// GetAPIKey godoc
//
// @Summary Get API Key
// @Description Get API key detail
// @Tags APIKey
// @Security BearerAuth
//
// @Param id path uint64 true "API Key ID"
//
// @Success 200 {object} param.APIKeyResponse
//
// @Router /api/v1/panel/apikey/get/{id} [get]
func (h *Handler) GetAPIKey(
	c echo.Context,
) (any, error) {

	id, err := helper.ParseUint(
		c.Param("id"),
	)

	if err != nil {
		return nil, echo.NewHTTPError(
			http.StatusBadRequest,
			"invalid id",
		)
	}

	result, err := h.userClient.GetAPIKey(
		c.Request().Context(),
		id,
	)

	if err != nil {
		return nil, err
	}

	return result, nil
}

// UpdateAPIKey godoc
//
// @Summary Update API Key
// @Tags APIKey
// @Security BearerAuth
//
// @Param id path uint64 true "API Key ID"
// @Param request body param.UpdateAPIKeyRequest true "Update Request"
//
// @Success 200 {object} param.APIKeyResponse
//
// @Router /api/v1/panel/apikey/update/{id} [put]
func (h *Handler) UpdateAPIKey(
	c echo.Context,
) (any, error) {

	id, err := helper.ParseUint(
		c.Param("id"),
	)

	if err != nil {
		return nil, echo.NewHTTPError(
			http.StatusBadRequest,
			"invalid id",
		)
	}

	var req param.UpdateAPIKeyRequest

	if err := c.Bind(&req); err != nil {
		return nil, echo.NewHTTPError(
			http.StatusBadRequest,
			"invalid request",
		)
	}

	req.ID = id

	result, err := h.userClient.UpdateAPIKey(
		c.Request().Context(),
		req,
	)

	if err != nil {
		return nil, err
	}

	return result, nil
}

// RevokeAPIKey godoc
//
// @Summary Revoke API Key
// @Tags APIKey
// @Security BearerAuth
//
// @Param id path uint64 true "API Key ID"
//
// @Success 200 {object} map[string]string
//
// @Router /api/v1/panel/apikey/revoke/{id} [post]
func (h *Handler) RevokeAPIKey(
	c echo.Context,
) (any, error) {

	id, err := helper.ParseUint(
		c.Param("id"),
	)

	if err != nil {
		return nil, echo.NewHTTPError(
			http.StatusBadRequest,
			"invalid id",
		)
	}

	message, err := h.userClient.RevokeAPIKey(
		c.Request().Context(),
		id,
	)

	if err != nil {
		return nil, err
	}

	return map[string]string{
		"message": message,
	}, nil
}

func apiKeyBindError(err error) error {
	var echoErr *echo.HTTPError
	var parseErr *time.ParseError

	if errors.As(err, &echoErr) &&
		errors.As(echoErr.Internal, &parseErr) {
		return echo.NewHTTPError(
			http.StatusBadRequest,
			"expiresAt must be a valid timestamp",
		)
	}

	return echo.NewHTTPError(
		http.StatusBadRequest,
		"invalid request",
	)
}
