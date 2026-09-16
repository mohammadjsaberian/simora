package main

import (
	"context"
	"log"

	"simora/internal/business/adapter/psql"
	applicationbusiness "simora/internal/business/application/business"
	"simora/internal/business/config"
	"simora/internal/business/event/consumer"
	businessrepo "simora/internal/business/repository/psql/business"
	domainbusiness "simora/internal/business/service/business"

	configloader "simora/pkg/config"
	natsclient "simora/pkg/nats"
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

	// =====================
	// Services
	// =====================

	businessDomainService := domainbusiness.New(
		businessRepository,
	)

	businessApplicationService := applicationbusiness.New(
		businessDomainService,
	)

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
	// Run
	// =====================

	select {}
}
