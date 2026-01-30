package modules

import (
	"fmt"
	"strings"
	"time"
)

func PrintReport(results []CheckResult) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("ОТЧЕТ О ПРОВЕРКЕ САЙТОВ")
	fmt.Println(strings.Repeat("=", 60))

	successCount := 0
	var totalTime time.Duration

	for _, result := range results {
		totalTime += result.ResponseTime
		if result.Success {
			successCount++
		}
	}

	fmt.Printf("Проверено сайтов: %d\n", len(results))
	fmt.Printf("Доступно: %d\n", successCount)
	fmt.Printf("Недоступно: %d\n", len(results)-successCount)
	if len(results) > 0 {
		fmt.Printf("Среднее время ответа: %v\n", totalTime/time.Duration(len(results)))
	}
	fmt.Println(strings.Repeat("-", 60))

	for i, result := range results {
		status := "🔴 НЕДОСТУПЕН"
		if result.Success {
			status = "🟢 ДОСТУПЕН"
			if result.ResponseTime > 2*time.Second {
				status = "🟡 МЕДЛЕННО"
			}
		}

		fmt.Printf("%d. %s\n", i+1, result.URL)
		fmt.Printf("   Статус: %s\n", status)
		if result.Success {
			fmt.Printf("   Код ответа: %d\n", result.StatusCode)
			fmt.Printf("   Время ответа: %v\n", result.ResponseTime)
		} else {
			fmt.Printf("   Ошибка: %s\n", result.Error)
		}
		fmt.Println()
	}

	fmt.Println(strings.Repeat("=", 60))
	uptime := 0.0
	if len(results) > 0 {
		uptime = float64(successCount) / float64(len(results)) * 100
	}
	fmt.Printf("Общая доступность: %.1f%%\n", uptime)
	fmt.Println(strings.Repeat("=", 60))
}
