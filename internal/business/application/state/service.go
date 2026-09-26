package state

import (
	"context"

	"simora/internal/business/entity"
)

type BusinessService interface {
	GetByTenantID(context.Context, uint64) (*entity.Business, error)
	Update(context.Context, *entity.Business) error
}

type CategoryService interface {
	Create(context.Context, *entity.Category) error
	GetByID(context.Context, uint64, uint64) (*entity.Category, error)
	GetByBusinessID(context.Context, uint64) ([]entity.Category, error)
}

type ProductService interface {
	GetByBusinessID(context.Context, uint64) ([]entity.Product, error)
}

type Repository interface {
	GetOrCreateSession(context.Context, uint64, entity.QuestionnaireMode, string) (*entity.QuestionnaireSession, error)
	GetSession(context.Context, uint64, entity.QuestionnaireMode, string) (*entity.QuestionnaireSession, error)
	ListSessions(context.Context, uint64, entity.QuestionnaireMode) ([]entity.QuestionnaireSession, error)
	GetAnswers(context.Context, uint64) (map[string]entity.QuestionnaireAnswer, error)
	UpsertAnswer(context.Context, uint64, entity.QuestionnaireAnswer, string) error
	CompleteSession(context.Context, uint64) error
	UpsertObservation(context.Context, *entity.BusinessObservation) error
	ListObservations(context.Context, uint64, entity.ObservationDomain, string) ([]entity.BusinessObservation, error)
	UpsertCategoryEconomics(context.Context, *entity.CategoryEconomics) error
	ListCategoryEconomics(context.Context, uint64, string) ([]entity.CategoryEconomics, error)
}

type Service struct {
	repository Repository
	businesses BusinessService
	categories CategoryService
	products   ProductService
}

func New(repository Repository, businesses BusinessService, categories CategoryService, products ProductService) *Service {
	return &Service{repository: repository, businesses: businesses, categories: categories, products: products}
}

func (s *Service) business(ctx context.Context, tenantID uint64) (*entity.Business, error) {
	return s.businesses.GetByTenantID(ctx, tenantID)
}
