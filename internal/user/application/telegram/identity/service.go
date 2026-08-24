package identity

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/auth"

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

type AuthService interface {
	GeneratePair(
		userID uint64,
		tenantID uint64,
		roleID uint64,
	) (auth.Pair, error)
}

type Service struct {
	tx transaction.Manager

	userService   UserService
	tenantService TenantService
	roleService   RoleService
	authService   AuthService

	validator *validator.Validator
}

func New(
	userService UserService,
	tenantService TenantService,
	roleService RoleService,
	authService AuthService,
	tx transaction.Manager,
) *Service {

	return &Service{
		userService:   userService,
		tenantService: tenantService,
		roleService:   roleService,
		authService:   authService,

		validator: validator.New(),

		tx: tx,
	}
}
