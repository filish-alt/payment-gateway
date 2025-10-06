package hash

import (
	"fmt"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	// MinPasswordLength minimum password length for security
	MinPasswordLength = 1
	// MaxPasswordLength maximum password length to prevent DoS
	MaxPasswordLength = 72 // bcrypt limit
	// BCryptCost recommended cost factor (12 = ~250ms on modern hardware)
	BCryptCost = 12
)

// HashingPassword hashes a password using bcrypt with proper validation
func HashingPassword(password string) (string, error) {
	// Validate password before hashing
	if err := validatePassword(password); err != nil {
		return "", fmt.Errorf("password validation failed: %w", err)
	}

	// Use bcrypt with recommended cost factor
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), BCryptCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}

	return string(bytes), nil
}

// CheckPasswordHash verifies a password against its hash with proper validation
func CheckPasswordHash(password, hash string) bool {
	// Validate inputs
	if password == "" || hash == "" {
		return false
	}

	// Validate password length to prevent DoS
	if len(password) > MaxPasswordLength {
		return false
	}

	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))

	return err == nil
}

// validatePassword performs comprehensive password validation
func validatePassword(password string) error {
	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	// Check UTF-8 validity
	if !utf8.ValidString(password) {
		return fmt.Errorf("password contains invalid UTF-8 characters")
	}

	// Check length constraints
	if len(password) < MinPasswordLength {
		return fmt.Errorf("password too short: minimum %d characters", MinPasswordLength)
	}

	if len(password) > MaxPasswordLength {
		return fmt.Errorf("password too long: maximum %d characters", MaxPasswordLength)
	}

	return nil
}
