package auth

import "errors"

var ErrInvalidAccessClaims = errors.New("invalid access token claims")

func (s *Service) VerifyBearerToken(
	authHeader string,
) (*Claims, error) {
	token, err := ExtractBearerToken(authHeader)
	if err != nil {
		return nil, err
	}

	return s.Parse(token)
}

// VerifyAccessBearerToken verifies both the JWT and the claims required to
// establish an authenticated request identity.
func (s *Service) VerifyAccessBearerToken(authHeader string) (*Claims, error) {
	claims, err := s.VerifyBearerToken(authHeader)
	if err != nil {
		return nil, err
	}

	if claims.Type != AccessToken || claims.UserID == 0 || claims.TenantID == 0 || claims.RoleID == 0 {
		return nil, ErrInvalidAccessClaims
	}

	return claims, nil
}
