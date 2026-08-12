package hasher

import "golang.org/x/crypto/bcrypt"

func (h *Hasher) VerifyPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte(password),
	)
}
