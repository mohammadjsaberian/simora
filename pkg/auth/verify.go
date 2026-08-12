package auth

func (s *Service) VerifyBearerToken(
	authHeader string,
) (*Claims, error) {
	token, err := ExtractBearerToken(authHeader)
	if err != nil {
		return nil, err
	}

	return s.Parse(token)
}
