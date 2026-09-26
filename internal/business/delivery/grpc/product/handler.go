package product

import (
	"context"

	productv1 "simora/contract/proto/business/v1/product"
	productapp "simora/internal/business/application/product"
	"simora/internal/business/entity"
	grpcpkg "simora/pkg/grpc"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	productv1.UnimplementedProductServiceServer
	useCase *productapp.Service
}

func New(useCase *productapp.Service) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.ProductResponse, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}

	created, err := h.useCase.CreateProduct(ctx, productapp.CreateRequest{
		TenantID: tenantID, Name: req.GetName(), Description: req.Description,
		CategoryID: req.GetCategoryId(), UnitPrice: req.GetUnitPrice(), UnitCost: req.GetUnitCost(),
		Status: statusFromProto(req.GetStatus()),
	})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return productResponse(created), nil
}

func (h *Handler) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.ProductResponse, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	result, err := h.useCase.GetProduct(ctx, productapp.GetRequest{TenantID: tenantID, ID: req.GetId()})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return productResponse(result), nil
}

func (h *Handler) ListProducts(ctx context.Context, _ *productv1.ListProductsRequest) (*productv1.ListProductsResponse, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	results, err := h.useCase.ListProducts(ctx, productapp.ListRequest{TenantID: tenantID})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}

	products := make([]*productv1.Product, 0, len(results))
	for i := range results {
		products = append(products, productToProto(&results[i]))
	}
	return &productv1.ListProductsResponse{Products: products}, nil
}

func (h *Handler) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.ProductResponse, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	updated, err := h.useCase.UpdateProduct(ctx, productapp.UpdateRequest{
		TenantID: tenantID, ID: req.GetId(), Name: req.GetName(), Description: req.Description,
		CategoryID: req.GetCategoryId(), UnitPrice: req.GetUnitPrice(), UnitCost: req.GetUnitCost(),
		Status: statusFromProto(req.GetStatus()),
	})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return productResponse(updated), nil
}

func (h *Handler) DeleteProduct(ctx context.Context, req *productv1.DeleteProductRequest) (*emptypb.Empty, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.useCase.DeleteProduct(ctx, productapp.DeleteRequest{TenantID: tenantID, ID: req.GetId()}); err != nil {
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

func productResponse(product *entity.Product) *productv1.ProductResponse {
	return &productv1.ProductResponse{Product: productToProto(product)}
}

func productToProto(product *entity.Product) *productv1.Product {
	return &productv1.Product{
		Id: product.ID, BusinessId: product.BusinessID, Name: product.Name,
		Description: product.Description, CategoryId: product.CategoryID,
		UnitPrice: product.UnitPrice, UnitCost: product.UnitCost,
		Status:    statusToProto(product.Status),
		CreatedAt: timestamppb.New(product.CreatedAt), UpdatedAt: timestamppb.New(product.UpdatedAt),
	}
}

func statusFromProto(status productv1.ProductStatus) entity.ProductStatus {
	switch status {
	case productv1.ProductStatus_PRODUCT_STATUS_ACTIVE:
		return entity.ProductStatusActive
	case productv1.ProductStatus_PRODUCT_STATUS_INACTIVE:
		return entity.ProductStatusInactive
	default:
		return ""
	}
}

func statusToProto(status entity.ProductStatus) productv1.ProductStatus {
	switch status {
	case entity.ProductStatusActive:
		return productv1.ProductStatus_PRODUCT_STATUS_ACTIVE
	case entity.ProductStatusInactive:
		return productv1.ProductStatus_PRODUCT_STATUS_INACTIVE
	default:
		return productv1.ProductStatus_PRODUCT_STATUS_UNSPECIFIED
	}
}
