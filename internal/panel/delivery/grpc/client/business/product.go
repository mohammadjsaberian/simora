package business

import (
	"context"
	"time"

	productv1 "simora/contract/proto/business/v1/product"
	"simora/internal/panel/param"
)

func (c *Client) CreateProduct(ctx context.Context, req param.CreateProductRequest) (param.Product, error) {
	resp, err := c.productClient.CreateProduct(ctx, &productv1.CreateProductRequest{
		Name: req.Name, Description: req.Description, CategoryId: req.CategoryID,
		UnitPrice: req.UnitPrice, UnitCost: req.UnitCost, Status: statusToProto(req.Status),
	})
	if err != nil {
		return param.Product{}, err
	}
	return productFromProto(resp.GetProduct()), nil
}

func (c *Client) GetProduct(ctx context.Context, id uint64) (param.Product, error) {
	resp, err := c.productClient.GetProduct(ctx, &productv1.GetProductRequest{Id: id})
	if err != nil {
		return param.Product{}, err
	}
	return productFromProto(resp.GetProduct()), nil
}

func (c *Client) ListProducts(ctx context.Context) ([]param.Product, error) {
	resp, err := c.productClient.ListProducts(ctx, &productv1.ListProductsRequest{})
	if err != nil {
		return nil, err
	}
	products := make([]param.Product, 0, len(resp.GetProducts()))
	for _, product := range resp.GetProducts() {
		products = append(products, productFromProto(product))
	}
	return products, nil
}

func (c *Client) UpdateProduct(ctx context.Context, id uint64, req param.UpdateProductRequest) (param.Product, error) {
	resp, err := c.productClient.UpdateProduct(ctx, &productv1.UpdateProductRequest{
		Id: id, Name: req.Name, Description: req.Description, CategoryId: req.CategoryID,
		UnitPrice: req.UnitPrice, UnitCost: req.UnitCost, Status: statusToProto(req.Status),
	})
	if err != nil {
		return param.Product{}, err
	}
	return productFromProto(resp.GetProduct()), nil
}

func (c *Client) DeleteProduct(ctx context.Context, id uint64) error {
	_, err := c.productClient.DeleteProduct(ctx, &productv1.DeleteProductRequest{Id: id})
	return err
}

func productFromProto(product *productv1.Product) param.Product {
	if product == nil {
		return param.Product{}
	}
	var createdAt, updatedAt time.Time
	if product.GetCreatedAt() != nil {
		createdAt = product.GetCreatedAt().AsTime()
	}
	if product.GetUpdatedAt() != nil {
		updatedAt = product.GetUpdatedAt().AsTime()
	}
	return param.Product{
		ID: product.GetId(), BusinessID: product.GetBusinessId(), CategoryID: product.GetCategoryId(), Name: product.GetName(),
		Description: product.Description,
		UnitPrice:   product.GetUnitPrice(), UnitCost: product.GetUnitCost(),
		Status: statusFromProto(product.GetStatus()), CreatedAt: createdAt, UpdatedAt: updatedAt,
	}
}

func statusToProto(status string) productv1.ProductStatus {
	switch status {
	case "ACTIVE":
		return productv1.ProductStatus_PRODUCT_STATUS_ACTIVE
	case "INACTIVE":
		return productv1.ProductStatus_PRODUCT_STATUS_INACTIVE
	default:
		return productv1.ProductStatus_PRODUCT_STATUS_UNSPECIFIED
	}
}

func statusFromProto(status productv1.ProductStatus) string {
	switch status {
	case productv1.ProductStatus_PRODUCT_STATUS_ACTIVE:
		return "ACTIVE"
	case productv1.ProductStatus_PRODUCT_STATUS_INACTIVE:
		return "INACTIVE"
	default:
		return ""
	}
}
