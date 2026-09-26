package business

import (
	"context"
	"time"

	categoryv1 "simora/contract/proto/business/v1/category"
	"simora/internal/panel/param"
)

func (c *Client) CreateCategory(ctx context.Context, req param.CategoryRequest) (param.Category, error) {
	resp, err := c.categoryClient.CreateCategory(ctx, &categoryv1.CreateCategoryRequest{Name: req.Name})
	if err != nil {
		return param.Category{}, err
	}
	return categoryFromProto(resp.GetCategory()), nil
}

func (c *Client) GetCategory(ctx context.Context, id uint64) (param.Category, error) {
	resp, err := c.categoryClient.GetCategory(ctx, &categoryv1.GetCategoryRequest{Id: id})
	if err != nil {
		return param.Category{}, err
	}
	return categoryFromProto(resp.GetCategory()), nil
}

func (c *Client) ListCategories(ctx context.Context) ([]param.Category, error) {
	resp, err := c.categoryClient.ListCategories(ctx, &categoryv1.ListCategoriesRequest{})
	if err != nil {
		return nil, err
	}
	categories := make([]param.Category, 0, len(resp.GetCategories()))
	for _, category := range resp.GetCategories() {
		categories = append(categories, categoryFromProto(category))
	}
	return categories, nil
}

func (c *Client) UpdateCategory(ctx context.Context, id uint64, req param.CategoryRequest) (param.Category, error) {
	resp, err := c.categoryClient.UpdateCategory(ctx, &categoryv1.UpdateCategoryRequest{Id: id, Name: req.Name})
	if err != nil {
		return param.Category{}, err
	}
	return categoryFromProto(resp.GetCategory()), nil
}

func (c *Client) DeleteCategory(ctx context.Context, id uint64) error {
	_, err := c.categoryClient.DeleteCategory(ctx, &categoryv1.DeleteCategoryRequest{Id: id})
	return err
}

func categoryFromProto(category *categoryv1.Category) param.Category {
	if category == nil {
		return param.Category{}
	}
	var createdAt, updatedAt time.Time
	if category.GetCreatedAt() != nil {
		createdAt = category.GetCreatedAt().AsTime()
	}
	if category.GetUpdatedAt() != nil {
		updatedAt = category.GetUpdatedAt().AsTime()
	}
	return param.Category{
		ID: category.GetId(), BusinessID: category.GetBusinessId(), Name: category.GetName(),
		CreatedAt: createdAt, UpdatedAt: updatedAt,
	}
}
