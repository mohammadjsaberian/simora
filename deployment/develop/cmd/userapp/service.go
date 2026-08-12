package main

import (
	"simora/internal/user/config"

	"simora/internal/user/repository/psql"
	tenantrepository "simora/internal/user/repository/tenant"

	tenantservice "simora/internal/user/service/tenant"
	tenantvalidator "simora/internal/user/validator/tenant"
)

type Application struct {
	TenantService   tenantservice.Service
	TenantValidator tenantvalidator.Validator
}

func buildApplication(cfg config.Config) *Application {

	db := psql.New(cfg.User.DB.PostgreSQL)

	tenantRepo := tenantrepository.New(db)

	tenantSvc := tenantservice.New(tenantRepo)

	tenantVal := tenantvalidator.New()

	return &Application{
		TenantService:   tenantSvc,
		TenantValidator: tenantVal,
	}
}
