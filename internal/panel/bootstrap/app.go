package bootstrap

import (
	"log"
	"simora/internal/panel/config"
	"simora/pkg/auth"

	"github.com/labstack/echo/v4"
)

type App struct {
	httpServer *echo.Echo
}

func New() (*App, error) {

	cfg := config.Load("env/panel.yml")
	log.Printf("%+v\n", cfg)

	userConn, err := newUserGRPC(
		cfg.Panel.GRPC.UserService.Address,
		cfg.Panel.ServiceAuth.APIKey,
	)
	if err != nil {
		return nil, err
	}
	businessConn, err := newBusinessGRPC(
		cfg.Panel.GRPC.BusinessService.Address,
		cfg.Panel.ServiceAuth.APIKey,
	)
	if err != nil {
		return nil, err
	}

	authService := auth.New(
		cfg.Panel.JWT.Secret,
		cfg.Panel.JWT.AccessTTL,
		cfg.Panel.JWT.RefreshTTL,
	)

	container := NewContainer(
		userConn,
		businessConn,
		authService,
	)

	server := NewHTTPServer(container, authService)

	return &App{
		httpServer: server,
	}, nil
}

func (a *App) Run() error {
	return a.httpServer.Start(":8000")
}
