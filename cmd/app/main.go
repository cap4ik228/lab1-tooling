package main

import (
	"fmt"
	"log"

	"github.com/cap4ik228/lab1-tooling/internal"
)

func main() {
	fmt.Println("=== Лабораторна робота №1: Налаштування інструментарію Go ===")
	fmt.Println("Розробник: cap4ik228")
	fmt.Println("------------------------------------------------------------")

	// Тестування валідатора паролів
	pass := "mySecretPass"
	if internal.IsStrongPassword(pass) {
		fmt.Printf("Пароль '%s' є надійним.\n", pass)
	} else {
		fmt.Printf("Пароль '%s' занадто короткий.\n", pass)
	}

	// Тестування валідатора Email
	email := "test@domain.com"
	isValid, err := internal.ValidateEmail(email)
	if err != nil {
		log.Fatalf("Критична помилка: %v", err)
	}
	fmt.Printf("Результат перевірки Email '%s': %v\n", email, isValid)

	fmt.Println("------------------------------------------------------------")
	fmt.Println("Програма завершила роботу успішно.")
}
