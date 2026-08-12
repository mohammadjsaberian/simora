package apikey

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"simora/internal/user/entity"
)

type Repository interface {
	Create(
		ctx context.Context,
		apiKey entity.APIKey,
	) (entity.APIKey, error)

	GetByID(
		ctx context.Context,
		id uint64,
		tenantID uint64,
	) (entity.APIKey, error)

	GetByTenantAndName(
		ctx context.Context,
		tenantID uint64,
		name string,
	) (entity.APIKey, error)

	List(
		ctx context.Context,
		tenantID uint64,
	) ([]entity.APIKey, error)

	Update(
		ctx context.Context,
		apiKey entity.APIKey,
		tenantID uint64,
	) (entity.APIKey, error)

	Revoke(
		ctx context.Context,
		id uint64,
		tenantID uint64,
	) error
}
type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
func (s *Service) GenerateKey() string {

	bytes := make([]byte, 32)

	_, _ = rand.Read(bytes)

	return "sk_" + hex.EncodeToString(bytes)
}
