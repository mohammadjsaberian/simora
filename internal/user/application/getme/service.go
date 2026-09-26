package getme

import (
	roleservice "simora/internal/user/service/role"
	tenantservice "simora/internal/user/service/tenant"
	userservice "simora/internal/user/service/user"
)

type Service struct {
	userService   *userservice.Service
	tenantService *tenantservice.Service
	roleService   *roleservice.Service
	bootstrap     BusinessBootstrap
}

type BusinessBootstrap struct {
	Currency string
	Timezone string
}

func New(
	userService *userservice.Service,
	tenantService *tenantservice.Service,
	roleService *roleservice.Service,
	bootstrap BusinessBootstrap,
) *Service {

	return &Service{
		userService:   userService,
		tenantService: tenantService,
		roleService:   roleService,
		bootstrap:     bootstrap,
	}
}
