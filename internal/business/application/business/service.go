package business

import (
	businessservice "simora/internal/business/service/business"
)

type Service struct {
	businessService *businessservice.Service
}

func New(
	businessService *businessservice.Service,
) *Service {
	return &Service{
		businessService: businessService,
	}
}
