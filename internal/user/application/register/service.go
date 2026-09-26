package register

import (
	"context"

	"simora/contract/events"
	"simora/internal/user/entity"

	"simora/pkg/auth"
	"simora/pkg/transaction"
	"simora/pkg/validator"
)

type AuthService interface {
	GeneratePair(
		userID uint64,
		tenantID uint64,
		roleID uint64,
	) (auth.Pair, error)
}

type UserService interface {
	Create(
		ctx context.Context,
		user entity.User,
		password string,
	) (entity.User, error)
}

type TenantService interface {
	Create(
		ctx context.Context,
		name string,
		tenantType entity.TenantBusinessType,
	) (entity.Tenant, error)
}

type RoleService interface {
	GetByName(
		ctx context.Context,
		name entity.RoleName,
	) (entity.Role, error)
}

type EventPublisher interface {
	PublishTenantCreated(
		ctx context.Context,
		event events.TenantCreated,
	) error
}

type NopEventPublisher struct{}

func (NopEventPublisher) PublishTenantCreated(context.Context, events.TenantCreated) error {
	return nil
}

type BusinessBootstrap struct {
	Currency string
	Timezone string
}

type Service struct {
	tx transaction.Manager

	userService   UserService
	tenantService TenantService
	roleService   RoleService
	authService   AuthService

	eventPublisher EventPublisher
	bootstrap      BusinessBootstrap

	validator *validator.Validator
}

func New(
	userService UserService,
	tenantService TenantService,
	roleService RoleService,
	authService AuthService,
	eventPublisher EventPublisher,
	bootstrap BusinessBootstrap,
	tx transaction.Manager,
) *Service {
	return &Service{
		userService:    userService,
		tenantService:  tenantService,
		roleService:    roleService,
		authService:    authService,
		eventPublisher: eventPublisher,
		bootstrap:      bootstrap,
		validator:      validator.New(),
		tx:             tx,
	}
}
