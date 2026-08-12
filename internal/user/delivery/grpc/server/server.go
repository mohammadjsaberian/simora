package server

import (
	apikeyv1 "simora/contract/proto/user/v1/apikey"
	getmev1 "simora/contract/proto/user/v1/getme"
	loginv1 "simora/contract/proto/user/v1/login"
	refreshv1 "simora/contract/proto/user/v1/refresh"
	registerv1 "simora/contract/proto/user/v1/register"
	refreshapp "simora/internal/user/application/refresh"

	getmeapp "simora/internal/user/application/getme"
	loginapp "simora/internal/user/application/login"
	registerapp "simora/internal/user/application/register"

	apikeyapp "simora/internal/user/application/apikey"
)

type Server struct {
	registerv1.UnimplementedRegisterServiceServer

	loginv1.UnimplementedLoginServiceServer

	getmev1.UnimplementedGetMeServiceServer
	refreshv1.UnimplementedRefreshServiceServer
	apikeyv1.UnimplementedAPIKeyServiceServer

	registerUC *registerapp.Service

	loginUC *loginapp.Service

	getMeUC *getmeapp.Service

	refreshUC *refreshapp.Service
	apiKeyUC  *apikeyapp.Service
}

func New(
	registerUC *registerapp.Service,
	loginUC *loginapp.Service,
	getMeUC *getmeapp.Service,
	refreshUC *refreshapp.Service,
	apiKeyUC *apikeyapp.Service,
) *Server {

	return &Server{

		registerUC: registerUC,
		loginUC:    loginUC,
		getMeUC:    getMeUC,
		refreshUC:  refreshUC,

		apiKeyUC: apiKeyUC,
	}
}
