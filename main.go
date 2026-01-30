package main

import (
	"fmt"
	"os"
	"time"

	"cl0tth/url_checker/modules"
)

func main() {
	help()

	fileManager := modules.NewFileManager("urls.txt")

	for {
		fmt.Print("\n> ")

		var command string
		fmt.Scanln(&command)

		switch command {
		case "check":
			urls := fileManager.ReadURLs()
			if len(urls) == 0 {
				fmt.Println("Файл пуст. Добавьте сайты командой add")
				continue
			}
			fmt.Printf("Проверяю %d сайтов...\n", len(urls))
			results := modules.CheckAll(urls, 5)
			modules.PrintReport(results)

		case "add":
			fmt.Print("Введите URL (с http:// или https://): ")
			var url string
			fmt.Scanln(&url)
			if url != "" {
				fileManager.AddURL(url)
				fmt.Println("Сайт добавлен!")
			}

		case "list":
			urls := fileManager.ReadURLs()
			if len(urls) == 0 {
				fmt.Println("Файл пуст")
			} else {
				fmt.Println("Список сайтов:")
				for i, url := range urls {
					fmt.Printf("%d. %s\n", i+1, url)
				}
			}

		case "remove":
			fmt.Print("Введите номер для удаления: ")
			var num int
			fmt.Scanln(&num)
			fileManager.RemoveURL(num)

		case "monitor":
			fmt.Print("Интервал проверки в секнудах (дефолт 3 секунды): ")
			var interval int
			fmt.Scanln(&interval)
			if interval < 3 {
				interval = 3
				fmt.Println("Минимальный интервал 3 секунды")
			}
			startMonitoring(fileManager, interval)

		case "clear":
			fileManager.Clear()
			fmt.Println("Файл очищен")

		case "help":
			help()

		case "exit":
			fmt.Println("Выход...")
			os.Exit(0)

		case "":

		default:
			fmt.Println("Неизвестная команда. Введите help для списка команд")
		}
	}
}

func startMonitoring(fm *modules.FileManager, interval int) {
	fmt.Printf("Начинаю мониторинг каждые %d секунд. Для остановки нажмите Ctrl+C\n", interval)
	fmt.Println("Статус: 🟢 - доступен, 🔴 - недоступен, ⏱️ - медленно")

	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			urls := fm.ReadURLs()
			if len(urls) > 0 {
				fmt.Printf("\n[%s] Проверка...\n", time.Now().Format("15:04:05"))
				results := modules.CheckAll(urls, 5)

				for i, result := range results {
					status := fmt.Sprintf("%d-🔴", i+1)
					if result.Success {
						if result.ResponseTime > 2*time.Second {
							status = fmt.Sprintf("%d-⏱️", i+1)
						} else {
							status = fmt.Sprintf("%d-🟢", i+1)
						}
					}
					fmt.Printf("%s ", status)
					if (i+1)%10 == 0 {
						fmt.Println()
					}
				}
				fmt.Println()
			}
		}
	}

}

func help() {
	fmt.Println("=== URL Checker ===")
	fmt.Println("Доступные команды:")
	fmt.Println("1. check - проверить все сайты из файла")
	fmt.Println("2. add <url> - добавить новый сайт")
	fmt.Println("3. list - показать все сайты")
	fmt.Println("4. remove <номер> - удалить сайт по номеру")
	fmt.Println("5. monitor <интервал> - мониторить с интервалом (сек)")
	fmt.Println("6. clear - очистить файл с сайтами")
	fmt.Println("7. exit - выход")
}
