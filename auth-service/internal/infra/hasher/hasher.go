package hasher

import "golang.org/x/crypto/bcrypt"

type Hasher struct{}

func (h *Hasher) GenerateHash(pass string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (h *Hasher) CompareHash(pass string, hash string) (bool, error) {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)); err != nil {
		return false, err
	}
	return true, nil
}
