package main

import (
	"fmt"
	"log"
	"net"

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

	"simora/internal/user/config"

	grpcserver "simora/internal/user/delivery/grpc/server"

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

	// =====================
	// GRPC Server
	// =====================

	server := grpcserver.New(
		registerUC,
		loginUC,
		getMeUC,
		refreshUC,
		apiKeyUC,
	)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(
			grpcserver.AuthInterceptor(authService),
		),
	)
	registerv1.RegisterRegisterServiceServer(
		grpcServer,
		server,
	)

	loginv1.RegisterLoginServiceServer(
		grpcServer,
		server,
	)

	getmev1.RegisterGetMeServiceServer(
		grpcServer,
		server,
	)

	refreshv1.RegisterRefreshServiceServer(
		grpcServer,
		server,
	)

	apikeyv1.RegisterAPIKeyServiceServer(
		grpcServer,
		server,
	)

	reflection.Register(
		grpcServer,
	)

	listener, err := net.Listen(
		"tcp",
		":50051",
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(
		"User gRPC server running on :50051",
	)

	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
