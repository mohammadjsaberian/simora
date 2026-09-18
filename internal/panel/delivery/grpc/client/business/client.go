package business

import (
	categoryv1 "simora/contract/proto/business/v1/category"
	productv1 "simora/contract/proto/business/v1/product"
	workspacev1 "simora/contract/proto/business/v1/workspace"

	"google.golang.org/grpc"
)

type Client struct {
	productClient   productv1.ProductServiceClient
	categoryClient  categoryv1.CategoryServiceClient
	workspaceClient workspacev1.BusinessWorkspaceServiceClient
}

func New(conn *grpc.ClientConn) *Client {
	return &Client{
		productClient:   productv1.NewProductServiceClient(conn),
		categoryClient:  categoryv1.NewCategoryServiceClient(conn),
		workspaceClient: workspacev1.NewBusinessWorkspaceServiceClient(conn),
	}
}
