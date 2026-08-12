package apikey

import (
	serviceapikey "simora/internal/user/service/apikey"
)

type Service struct {
	apiKeyService *serviceapikey.Service
}

func New(
	apiKeyService *serviceapikey.Service,
) *Service {

	return &Service{
		apiKeyService: apiKeyService,
	}
}
