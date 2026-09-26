package business

import (
	"context"

	"simora/internal/panel/param"
	grpcpkg "simora/pkg/grpc"

	"google.golang.org/grpc/codes"
)

type profileBusinessClient interface {
	GetBusinessProfile(context.Context) (param.BusinessProfile, error)
	EnsureBusinessProfile(context.Context, param.BusinessBootstrap) (param.BusinessProfile, error)
}

type profileUserClient interface {
	GetMe(context.Context) (param.GetMeResponse, error)
}

type ProfileResolver struct {
	business profileBusinessClient
	users    profileUserClient
}

func NewProfileResolver(business profileBusinessClient, users profileUserClient) *ProfileResolver {
	return &ProfileResolver{business: business, users: users}
}

func (r *ProfileResolver) Resolve(ctx context.Context) (param.BusinessProfile, error) {
	profile, err := r.business.GetBusinessProfile(ctx)
	if err == nil || !grpcpkg.IsCode(err, codes.NotFound) {
		return profile, err
	}

	identity, err := r.users.GetMe(ctx)
	if err != nil {
		if grpcpkg.IsCode(err, codes.NotFound) {
			return param.BusinessProfile{}, grpcpkg.Unauthenticated("authenticated user no longer exists")
		}
		return param.BusinessProfile{}, err
	}
	tenantID, err := grpcpkg.TenantIDFromContext(ctx)
	if err != nil || tenantID == 0 {
		return param.BusinessProfile{}, grpcpkg.Unauthenticated("authentication required")
	}
	if identity.Tenant.ID != tenantID {
		return param.BusinessProfile{}, grpcpkg.PermissionDenied("tenant identity mismatch")
	}

	return r.business.EnsureBusinessProfile(ctx, param.BusinessBootstrap{
		Name: identity.Tenant.Name, BusinessType: identity.Tenant.BusinessType,
		Currency: identity.BusinessCurrency, Timezone: identity.BusinessTimezone,
	})
}
