package internal

import (
	"errors"
	"strings"
)

// ValidateEmail перевіряє Email на наявність базових ознак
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

// IsStrongPassword перевіряє довжину пароля
func IsStrongPassword(password string, minLen int) bool {
	return len(strings.TrimSpace(password)) >= minLen
}

// SystemLeakFunction штучно демонструє обробку черги, де горутина зависає назавжди
func SystemLeakFunction(data string) {
	ch := make(chan int) // небуферизований канал
	go func() {
		// Горутина засинає тут назавжди, бо ніхто ніколи не відправить дані в канал і не закриє його
		val := <-ch
		_ = val
	}()
}
