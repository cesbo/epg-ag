package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

const (
	TARGET_URL = "http://localhost:5000/"
)

func main() {
	filePath := filepath.Join("assets", "example_events", "event_1.json")

	entries, err := os.ReadDir("assets/example_events")
	if err != nil {
		panic(fmt.Errorf("не удалось открыть директорию: %v", err))
	}

	for _, entry := range entries {
		fmt.Println(entry.Name())
	}

	if err := sendJSONFile(filePath, TARGET_URL); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}
	fmt.Println("JSON-файл успешно отправлен!")
}

func sendJSONFile(filePath, url string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("не удалось прочитать файл: %v", err)
	}

	log.Println("=====")
	log.Println(data)
	log.Println("=====")

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("не удалось создать запрос: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("не удалось отправить запрос: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK &&
		resp.StatusCode != http.StatusCreated &&
		resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("сервер вернул ошибку: %s - %s", resp.Status, body)
	}

	if err != nil {
		return fmt.Errorf("не удалось прочитать ответ: %v", err)
	}
	fmt.Printf("Ответ сервера: %s\n", body)

	return nil
}
