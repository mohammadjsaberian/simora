package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"strconv"

	categoryv1 "simora/contract/proto/business/v1/category"
	productv1 "simora/contract/proto/business/v1/product"
	statev1 "simora/contract/proto/business/v1/state"
	workspacev1 "simora/contract/proto/business/v1/workspace"
	"simora/internal/business/adapter/psql"
	applicationbusiness "simora/internal/business/application/business"
	applicationcategory "simora/internal/business/application/category"
	applicationproduct "simora/internal/business/application/product"
	applicationsetup "simora/internal/business/application/setup"
	applicationstate "simora/internal/business/application/state"
	"simora/internal/business/config"
	categoryhandler "simora/internal/business/delivery/grpc/category"
	producthandler "simora/internal/business/delivery/grpc/product"
	statehandler "simora/internal/business/delivery/grpc/state"
	workspacehandler "simora/internal/business/delivery/grpc/workspace"
	"simora/internal/business/event/consumer"
	businessrepo "simora/internal/business/repository/psql/business"
	categoryrepo "simora/internal/business/repository/psql/category"
	productrepo "simora/internal/business/repository/psql/product"
	staterepo "simora/internal/business/repository/psql/state"
	domainbusiness "simora/internal/business/service/business"
	domaincategory "simora/internal/business/service/category"
	domainproduct "simora/internal/business/service/product"

	"simora/pkg/auth"
	configloader "simora/pkg/config"
	grpcpkg "simora/pkg/grpc"
	natsclient "simora/pkg/nats"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	ctx := context.Background()

	var cfg config.Config

	if err := configloader.Load("env/business.yml", &cfg); err != nil {
		log.Fatal(err)
	}

	// =====================
	// Database
	// =====================

	db := psql.New(
		cfg.Business.DB.PostgreSQL,
	)
	defer db.Conn().Close()

	// =====================
	// Repository
	// =====================

	businessRepository := businessrepo.New(
		db,
	)
	productRepository := productrepo.New(db)
	categoryRepository := categoryrepo.New(db)
	stateRepository := staterepo.New(db)

	// =====================
	// Services
	// =====================

	businessDomainService := domainbusiness.New(
		businessRepository,
	)

	businessApplicationService := applicationbusiness.New(
		businessDomainService,
	)
	productDomainService := domainproduct.New(productRepository)
	categoryDomainService := domaincategory.New(categoryRepository)
	productApplicationService := applicationproduct.New(
		productDomainService,
		businessDomainService,
		categoryDomainService,
	)
	categoryApplicationService := applicationcategory.New(
		categoryDomainService,
		businessDomainService,
	)
	setupApplicationService := applicationsetup.New(
		businessDomainService,
		categoryDomainService,
	)
	stateApplicationService := applicationstate.New(
		stateRepository,
		businessDomainService,
		categoryDomainService,
		productDomainService,
	)

	authService := auth.New(
		cfg.Business.JWT.Secret,
		cfg.Business.JWT.AccessTTL,
		cfg.Business.JWT.RefreshTTL,
	)
	if len(cfg.Business.ServiceAuth.APIKeys) == 0 {
		log.Fatal("business service auth api_keys are not configured")
	}

	// =====================
	// NATS
	// =====================

	nats, err := natsclient.New(natsclient.Config{
		URL:            cfg.Business.NATS.URL,
		Name:           cfg.Business.NATS.Name,
		ConnectTimeout: cfg.Business.NATS.ConnectTimeout,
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

	natsConsumer := natsclient.NewConsumer(
		jetStream.Context(),
	)

	// =====================
	// Event Consumers
	// =====================

	tenantCreatedConsumer := consumer.NewTenantCreatedConsumer(
		natsConsumer,
		businessApplicationService,
	)

	if err := tenantCreatedConsumer.Subscribe(ctx); err != nil {
		log.Fatal(err)
	}

	// =====================
	// gRPC
	// =====================

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(
			grpcpkg.AuthInterceptor(authService, cfg.Business.ServiceAuth.APIKeys),
		),
	)
	productv1.RegisterProductServiceServer(
		grpcServer,
		producthandler.New(productApplicationService),
	)
	categoryv1.RegisterCategoryServiceServer(
		grpcServer,
		categoryhandler.New(categoryApplicationService),
	)
	workspacev1.RegisterBusinessWorkspaceServiceServer(
		grpcServer,
		workspacehandler.New(setupApplicationService, businessApplicationService),
	)
	statev1.RegisterBusinessStateServiceServer(
		grpcServer,
		statehandler.New(stateApplicationService),
	)
	reflection.Register(grpcServer)

	listener, err := net.Listen(
		"tcp",
		":"+strconv.Itoa(cfg.Business.GRPCServer.Port),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Business gRPC server running on :%d\n", cfg.Business.GRPCServer.Port)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
