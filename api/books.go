package api

import (
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const URL = "https://www.litres.ru/static/ds/partners_utf.yml.gz"
const FILENAME = "books.yml"

func GetArchive() error {
	// Создаем HTTP клиент с таймаутами
	client := &http.Client{
		Timeout: 30 * time.Minute, // Долгий таймаут для большого файла
	}

	// Выполняем запрос
	resp, err := client.Get(URL)
	if err != nil {
		return fmt.Errorf("ошибка запроса: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ошибка HTTP: %s", resp.Status)
	}

	// Создаем reader для gzip
	gzReader, err := gzip.NewReader(resp.Body)
	if err != nil {
		return fmt.Errorf("ошибка создания gzip reader: %w", err)
	}
	defer gzReader.Close()

	// Создаем файл для записи
	out, err := os.Create(FILENAME)
	if err != nil {
		return fmt.Errorf("ошибка создания файла: %w", err)
	}
	defer out.Close()

	// Потоковое копирование с буферизацией
	buffer := make([]byte, 32*1024) // 32KB буфер
	_, err = io.CopyBuffer(out, gzReader, buffer)
	if err != nil {
		return fmt.Errorf("ошибка копирования: %w", err)
	}

	fmt.Println("Файл успешно скачан и распакован")
	return nil
}
