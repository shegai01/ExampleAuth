package authservice

import "golang.org/x/crypto/bcrypt"

func HashPassword(pass string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
}

func ComparePassword(hassPassword []byte, pass string) error {
	return bcrypt.CompareHashAndPassword(hassPassword, []byte(pass))
}
