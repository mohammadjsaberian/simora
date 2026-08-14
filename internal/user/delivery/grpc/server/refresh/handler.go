package refresh

import (
	refreshv1 "simora/contract/proto/user/v1/refresh"

	refreshapp "simora/internal/user/application/refresh"
)

type Handler struct {
	refreshv1.UnimplementedRefreshServiceServer

	refreshUC *refreshapp.Service
}

func NewHandler(
	refreshUC *refreshapp.Service,
) *Handler {
	return &Handler{
		refreshUC: refreshUC,
	}
}
