package main

import (
	"fmt"
	"log"
	"net"

	telegramv1 "simora/contract/proto/telegram/v1/user"
	apikeyv1 "simora/contract/proto/user/v1/apikey"
	getmev1 "simora/contract/proto/user/v1/getme"
	loginv1 "simora/contract/proto/user/v1/login"
	refreshv1 "simora/contract/proto/user/v1/refresh"
	registerv1 "simora/contract/proto/user/v1/register"

	apikeyapp "simora/internal/user/application/apikey"
	getmeapp "simora/internal/user/application/getme"
	loginapp "simora/internal/user/application/login"
	refreshapp "simora/internal/user/application/refresh"
	registerapp "simora/internal/user/application/register"
	telegramauth "simora/internal/user/application/telegram/auth"

	"simora/internal/user/config"

	apikeyhandler "simora/internal/user/delivery/grpc/server/apikey"
	getmehandler "simora/internal/user/delivery/grpc/server/getme"
	loginhandler "simora/internal/user/delivery/grpc/server/login"
	refreshhandler "simora/internal/user/delivery/grpc/server/refresh"
	registerhandler "simora/internal/user/delivery/grpc/server/register"
	telegramhandler "simora/internal/user/delivery/grpc/server/telegram"

	"simora/internal/user/repository/psql"
	apikeyrepo "simora/internal/user/repository/psql/apikey"
	rolerepo "simora/internal/user/repository/psql/role"
	tenantrepo "simora/internal/user/repository/psql/tenant"
	userrepo "simora/internal/user/repository/psql/user"

	apikeyservice "simora/internal/user/service/apikey"
	roleservice "simora/internal/user/service/role"
	tenantservice "simora/internal/user/service/tenant"
	userservice "simora/internal/user/service/user"

	"simora/pkg/auth"
	grpcpkg "simora/pkg/grpc"
	"simora/pkg/hasher"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg := config.Load("env/user.yml")

	// =====================
	// Database
	// =====================

	db := psql.New(
		cfg.User.DB.PostgreSQL,
	)

	// =====================
	// Repositories
	// =====================

	userRepo := userrepo.New(db)
	roleRepo := rolerepo.New(db)
	tenantRepo := tenantrepo.New(db)
	apiKeyRepo := apikeyrepo.New(db)

	// =====================
	// Services
	// =====================

	userService := userservice.New(
		userRepo,
		hasher.New(),
	)

	roleService := roleservice.New(
		roleRepo,
	)

	tenantService := tenantservice.New(
		tenantRepo,
	)

	apiKeyService := apikeyservice.New(
		apiKeyRepo,
	)

	authService := auth.New(
		cfg.User.JWT.Secret,
		cfg.User.JWT.AccessTTL,
		cfg.User.JWT.RefreshTTL,
	)

	txManager := psql.NewTxManager(db)

	// =====================
	// UseCases
	// =====================

	registerUC := registerapp.New(
		userService,
		tenantService,
		roleService,
		authService,
		txManager,
	)

	loginUC := loginapp.New(
		userService,
		authService,
	)

	getMeUC := getmeapp.New(
		userService,
		tenantService,
		roleService,
	)

	refreshUC := refreshapp.New(
		userService,
		authService,
	)

	apiKeyUC := apikeyapp.New(
		apiKeyService,
	)

	telegramUC := telegramauth.New(
		userService,
		tenantService,
		roleService,
		authService,
		txManager,
	)

	// =====================
	// Handlers
	// =====================

	registerHandler := registerhandler.NewHandler(
		registerUC,
	)

	loginHandler := loginhandler.NewHandler(
		loginUC,
	)

	getMeHandler := getmehandler.NewHandler(
		getMeUC,
	)

	refreshHandler := refreshhandler.NewHandler(
		refreshUC,
	)

	apiKeyHandler := apikeyhandler.NewHandler(
		apiKeyUC,
	)

	telegramHandler := telegramhandler.NewHandler(
		telegramUC,
	)

	// =====================
	// gRPC Server
	// =====================

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(
			grpcpkg.AuthInterceptor(authService),
		),
	)

	// =====================
	// Register Handlers
	// =====================

	registerv1.RegisterRegisterServiceServer(
		grpcServer,
		registerHandler,
	)

	loginv1.RegisterLoginServiceServer(
		grpcServer,
		loginHandler,
	)

	getmev1.RegisterGetMeServiceServer(
		grpcServer,
		getMeHandler,
	)

	refreshv1.RegisterRefreshServiceServer(
		grpcServer,
		refreshHandler,
	)

	apikeyv1.RegisterAPIKeyServiceServer(
		grpcServer,
		apiKeyHandler,
	)

	telegramv1.RegisterTelegramIdentityServiceServer(
		grpcServer,
		telegramHandler,
	)

	reflection.Register(grpcServer)

	// =====================
	// Listen
	// =====================

	listener, err := net.Listen(
		"tcp",
		":50051",
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("User gRPC server running on :50051")

	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
