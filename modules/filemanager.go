package modules

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type FileManager struct {
	filename string
}

func NewFileManager(filename string) *FileManager {
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		file, _ := os.Create(filename)
		file.Close()
	}
	return &FileManager{filename: filename}
}

func (fm *FileManager) ReadURLs() []string {
	file, err := os.Open(fm.filename)
	if err != nil {
		return []string{}
	}
	defer file.Close()

	var urls []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		url := strings.TrimSpace(scanner.Text())
		if url != "" && !strings.HasPrefix(url, "#") {
			urls = append(urls, url)
		}
	}
	return urls
}

func (fm *FileManager) AddURL(url string) {
	urls := fm.ReadURLs()
	for _, existing := range urls {
		if existing == url {
			return
		}
	}

	file, err := os.OpenFile(fm.filename, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer file.Close()

	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	file.WriteString(url + "\n")
}

func (fm *FileManager) RemoveURL(num int) {
	if num < 1 {
		fmt.Println("Неверный номер")
		return
	}

	urls := fm.ReadURLs()
	if num > len(urls) {
		fmt.Println("Такого номера нет")
		return
	}

	urls = append(urls[:num-1], urls[num:]...)

	file, err := os.Create(fm.filename)
	if err != nil {
		fmt.Println("Ошибка при удалении:", err)
		return
	}
	defer file.Close()

	for _, url := range urls {
		file.WriteString(url + "\n")
	}

	fmt.Printf("Сайт №%d удален\n", num)
}

func (fm *FileManager) Clear() {
	os.WriteFile(fm.filename, []byte{}, 0644)
}
