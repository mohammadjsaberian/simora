package auth

import "time"

type Service struct {
	secret string

	accessTTL  time.Duration
	refreshTTL time.Duration
}

func New(
	secret string,
	accessTTL time.Duration,
	refreshTTL time.Duration,
) *Service {

	return &Service{
		secret: secret,

		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}
