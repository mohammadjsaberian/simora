package auth

import (
	"context"

	"simora/internal/user/entity"

	"simora/pkg/transaction"
	"simora/pkg/validator"
)

type UserService interface {
	GetByTelegramUserID(
		ctx context.Context,
		telegramUserID int64,
	) (entity.User, error)

	CreateWithoutPassword(
		ctx context.Context,
		user entity.User,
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

type Service struct {
	tx transaction.Manager

	userService   UserService
	tenantService TenantService
	roleService   RoleService

	validator *validator.Validator
}

func New(
	userService UserService,
	tenantService TenantService,
	roleService RoleService,
	tx transaction.Manager,
) *Service {

	return &Service{
		userService:   userService,
		tenantService: tenantService,
		roleService:   roleService,

		validator: validator.New(),

		tx: tx,
	}
}
