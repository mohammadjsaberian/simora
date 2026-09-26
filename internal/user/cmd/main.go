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
	telegramgetmeapp "simora/internal/user/application/telegram/getme"
	telegramauth "simora/internal/user/application/telegram/identity"

	"simora/internal/user/config"

	apikeyhandler "simora/internal/user/delivery/grpc/server/apikey"
	getmehandler "simora/internal/user/delivery/grpc/server/getme"
	loginhandler "simora/internal/user/delivery/grpc/server/login"
	refreshhandler "simora/internal/user/delivery/grpc/server/refresh"
	registerhandler "simora/internal/user/delivery/grpc/server/register"
	telegramgetmehandler "simora/internal/user/delivery/grpc/server/telegram/getme"
	telegramidentityhandler "simora/internal/user/delivery/grpc/server/telegram/identity"

	"simora/internal/user/event/publisher"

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
	configloader "simora/pkg/config"
	grpcpkg "simora/pkg/grpc"
	"simora/pkg/hasher"
	natsclient "simora/pkg/nats"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	var cfg config.Config

	if err := configloader.Load("env/user.yml", &cfg); err != nil {
		log.Fatal(err)
	}

	// =====================
	// Database
	// =====================

	db := psql.New(
		cfg.User.DB.PostgreSQL,
	)
	defer db.Conn().Close()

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

	if len(cfg.User.ServiceAuth.APIKeys) == 0 {
		log.Fatal(
			"user service auth api_keys are not configured",
		)
	}

	txManager := psql.NewTxManager(db)

	// =====================
	// NATS
	// =====================

	nats, err := natsclient.New(natsclient.Config{
		URL:            cfg.User.NATS.URL,
		Name:           cfg.User.NATS.Name,
		ConnectTimeout: cfg.User.NATS.ConnectTimeout,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer nats.Close()

	jetStream, err := natsclient.NewJetStream(nats)
	if err != nil {
		log.Fatal(err)
	}

	stream := natsclient.NewStream(
		jetStream.Context(),
	)

	if err := stream.Ensure(); err != nil {
		log.Fatal(err)
	}

	natsPublisher := natsclient.NewPublisher(
		jetStream.Context(),
	)

	tenantCreatedPublisher := publisher.NewTenantCreatedPublisher(
		natsPublisher,
	)

	// =====================
	// UseCases
	// =====================

	registerUC := registerapp.New(
		userService,
		tenantService,
		roleService,
		authService,
		tenantCreatedPublisher,
		registerapp.BusinessBootstrap{
			Currency: cfg.User.Bootstrap.Currency,
			Timezone: cfg.User.Bootstrap.Timezone,
		},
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
		getmeapp.BusinessBootstrap{
			Currency: cfg.User.Bootstrap.Currency,
			Timezone: cfg.User.Bootstrap.Timezone,
		},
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
		tenantCreatedPublisher,
		telegramauth.BusinessBootstrap{
			Currency: cfg.User.Bootstrap.Currency,
			Timezone: cfg.User.Bootstrap.Timezone,
		},
		txManager,
	)

	telegramGetMeUC := telegramgetmeapp.New(
		userService,
		tenantService,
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

	telegramIdentityHandler := telegramidentityhandler.NewHandler(
		telegramUC,
	)

	telegramGetMeHandler := telegramgetmehandler.New(
		telegramGetMeUC,
	)

	// =====================
	// gRPC Server
	// =====================

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(
			grpcpkg.AuthInterceptor(
				authService,
				cfg.User.ServiceAuth.APIKeys,
			),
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
		telegramIdentityHandler,
	)

	telegramv1.RegisterTelegramGetMeServiceServer(
		grpcServer,
		telegramGetMeHandler,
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
