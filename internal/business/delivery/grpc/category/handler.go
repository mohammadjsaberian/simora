package category

import (
	"context"

	categoryv1 "simora/contract/proto/business/v1/category"
	categoryapp "simora/internal/business/application/category"
	"simora/internal/business/entity"
	grpcpkg "simora/pkg/grpc"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	categoryv1.UnimplementedCategoryServiceServer
	useCase *categoryapp.Service
}

func New(useCase *categoryapp.Service) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) CreateCategory(ctx context.Context, req *categoryv1.CreateCategoryRequest) (*categoryv1.CategoryResponse, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := h.useCase.CreateCategory(ctx, categoryapp.CreateRequest{TenantID: tenantID, Name: req.GetName()})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return response(result), nil
}

func (h *Handler) GetCategory(ctx context.Context, req *categoryv1.GetCategoryRequest) (*categoryv1.CategoryResponse, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := h.useCase.GetCategory(ctx, categoryapp.IDRequest{TenantID: tenantID, ID: req.GetId()})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return response(result), nil
}

func (h *Handler) ListCategories(ctx context.Context, _ *categoryv1.ListCategoriesRequest) (*categoryv1.ListCategoriesResponse, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	results, err := h.useCase.ListCategories(ctx, categoryapp.ListRequest{TenantID: tenantID})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	categories := make([]*categoryv1.Category, 0, len(results))
	for i := range results {
		categories = append(categories, toProto(&results[i]))
	}
	return &categoryv1.ListCategoriesResponse{Categories: categories}, nil
}

func (h *Handler) UpdateCategory(ctx context.Context, req *categoryv1.UpdateCategoryRequest) (*categoryv1.CategoryResponse, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := h.useCase.UpdateCategory(ctx, categoryapp.UpdateRequest{TenantID: tenantID, ID: req.GetId(), Name: req.GetName()})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return response(result), nil
}

func (h *Handler) DeleteCategory(ctx context.Context, req *categoryv1.DeleteCategoryRequest) (*emptypb.Empty, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.useCase.DeleteCategory(ctx, categoryapp.IDRequest{TenantID: tenantID, ID: req.GetId()}); err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return &emptypb.Empty{}, nil
}

func tenantID(ctx context.Context) (uint64, error) {
	id, err := grpcpkg.TenantIDFromContext(ctx)
	if err != nil || id == 0 {
		return 0, grpcpkg.Unauthenticated("authentication required")
	}
	return id, nil
}

func response(category *entity.Category) *categoryv1.CategoryResponse {
	return &categoryv1.CategoryResponse{Category: toProto(category)}
}

func toProto(category *entity.Category) *categoryv1.Category {
	return &categoryv1.Category{
		Id: category.ID, BusinessId: category.BusinessID, Name: category.Name,
		CreatedAt: timestamppb.New(category.CreatedAt), UpdatedAt: timestamppb.New(category.UpdatedAt),
	}
}
