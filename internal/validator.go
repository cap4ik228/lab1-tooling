package internal

import (
	"errors"
	"strings"
)

// ValidateEmail перевіряє, чи містить рядок базові ознаки email-адреси
func ValidateEmail(email string) (bool, error) {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" {
		return false, errors.New("email cannot be empty")
	}
	if !strings.Contains(trimmed, "@") || !strings.Contains(trimmed, ".") {
		return false, nil
	}
	return true, nil
}

// IsStrongPassword перевіряє, чи довжина пароля становить не менше заданого ліміту
func IsStrongPassword(password string, minLen int) bool {
	return len(strings.TrimSpace(password)) >= minLen
}
