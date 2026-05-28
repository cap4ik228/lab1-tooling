package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof" // Обов'язково для активації pprof
	"time"

	"github.com/cap4ik228/lab1-tooling/internal"
)

func main() {
	fmt.Println("=== Лабораторна робота №3: Діагностика pprof ===")
	fmt.Println("Розробник: cap4ik228")

	// 1. ЗАПУСКАЄМО HTTP-СЕРВЕР ДЛЯ PPROF У ОКРЕМІЙ ГОРУТИНІ
	go func() {
		log.Println("Запуск pprof сервера на http://localhost:6060/debug/pprof/")
		if err := http.ListenAndServe("localhost:6060", nil); err != nil {
			log.Printf("Не вдалося запустити pprof сервер: %v", err)
		}
	}()

	// 2. Імітація тривалої роботи програми, щоб ми встигли зняти метрики
	fmt.Println("Програма працює та очікує діагностики...")
	for i := 0; i < 100; i++ {
		// Виклик функції, що імітує витік або навантаження
		internal.SystemLeakFunction(fmt.Sprintf("user_%d@example.com", i))
		time.Sleep(1 * time.Second) // Даємо програмі час «пожити»
	}

	fmt.Println("Програма завершила роботу.")
}
