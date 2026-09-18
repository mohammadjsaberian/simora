package product

import "context"

func (s *Service) DeleteProduct(ctx context.Context, req DeleteRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}
	businessID, err := s.businessID(ctx, req.TenantID)
	if err != nil {
		return err
	}
	return s.productService.Delete(ctx, businessID, req.ID)
}
