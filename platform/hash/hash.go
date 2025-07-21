package hash

import (
	"golang.org/x/crypto/bcrypt"
)

func HashingPassword(password string) (string, error) {
	// Use bcrypt with higher cost factor for better security
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 15)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
