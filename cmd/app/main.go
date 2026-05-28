package main

import (
	"fmt"
	"log"

	"github.com/cap4ik228/lab1-tooling/internal"
	"github.com/spf13/viper"
)

func main() {
	fmt.Println("=== Лабораторна робота №2: Управління залежностями ===")
	fmt.Println("Розробник: cap4ik228")
	fmt.Println("-----------------------------------------------------")

	// Налаштування Viper для читання файлу config.yaml
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Помилка читання файлу конфігурації: %v", err)
	}

	// Отримання налаштування
	minPasswordLen := viper.GetInt("validation.min_password_len")
	fmt.Printf("[Config] Мінімальна довжина пароля встановлена на: %d символів\n\n", minPasswordLen)

	// Перевірка логіки програми
	pass := "mySecretPass"
	if internal.IsStrongPassword(pass, minPasswordLen) {
		fmt.Printf("Пароль '%s' є надійним.\n", pass)
	} else {
		fmt.Printf("Пароль '%s' занадто короткий.\n", pass)
	}

	email := "test@domain.com"
	isValid, err := internal.ValidateEmail(email)
	if err != nil {
		log.Fatalf("Критична помилка: %v", err)
	}
	fmt.Printf("Результат перевірки Email '%s': %v\n", email, isValid)
	fmt.Println("-----------------------------------------------------")
}
