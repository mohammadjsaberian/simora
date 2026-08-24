package getme

import (
	tenantservice "simora/internal/user/service/tenant"
	userservice "simora/internal/user/service/user"
)

type Service struct {
	userService   *userservice.Service
	tenantService *tenantservice.Service
}

func New(
	userService *userservice.Service,
	tenantService *tenantservice.Service,
) *Service {
	return &Service{
		userService:   userService,
		tenantService: tenantService,
	}
}
