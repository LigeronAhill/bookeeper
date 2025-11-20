package api

import (
	"bookeeper/models"
	"compress/gzip"
	"encoding/xml"
	"fmt"
	"io"
	"log"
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
	defer func() {
		err = resp.Body.Close()
		if err != nil {
			fmt.Println(err)
			return
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ошибка HTTP: %s", resp.Status)
	}

	// Создаем reader для gzip
	gzReader, err := gzip.NewReader(resp.Body)
	if err != nil {
		return fmt.Errorf("ошибка создания gzip reader: %w", err)
	}
	defer func() {
		err = gzReader.Close()
		if err != nil {
			fmt.Println(err)
			return
		}
	}()

	// Создаем файл для записи
	out, err := os.Create(FILENAME)
	if err != nil {
		return fmt.Errorf("ошибка создания файла: %w", err)
	}
	defer func() {
		err = out.Close()
		if err != nil {
			fmt.Println(err)
			return
		}
	}()

	// Потоковое копирование с буферизацией
	buffer := make([]byte, 32*1024) // 32KB буфер
	_, err = io.CopyBuffer(out, gzReader, buffer)
	if err != nil {
		return fmt.Errorf("ошибка копирования: %w", err)
	}

	fmt.Println("Файл успешно скачан и распакован")
	return nil
}

func GetOffers() ([]*models.Offer, error) {
	f, err := os.Open(FILENAME)
	if err != nil {
		log.Printf("error open file: %v", err)
		return nil, err
	}
	defer func() {
		err = f.Close()
		if err != nil {
			fmt.Println(err)
			return
		}
	}()
	decoder := xml.NewDecoder(f)
	var result []*models.Offer

	for {
		tok, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Printf("error decode token: %v", err)
			return nil, err
		}
		if tok == nil {
			break
		}

		switch tp := tok.(type) {
		case xml.StartElement:
			if tp.Name.Local == "offer" {
				var b models.Offer
				err := decoder.DecodeElement(&b, &tp)
				if err != nil {
					log.Printf("error decode element: %v", err)
					return nil, err
				}
				result = append(result, &b)
			}
		}
	}
	return result, nil
}
func GetCategories() ([]*models.Category, error) {
	f, err := os.Open(FILENAME)
	if err != nil {
		log.Printf("error open file: %v", err)
		return nil, err
	}
	defer func() {
		err = f.Close()
		if err != nil {
			fmt.Println(err)
			return
		}
	}()
	decoder := xml.NewDecoder(f)
	var result []*models.Category

	for {
		tok, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Printf("error decode token: %v", err)
			return nil, err
		}
		if tok == nil {
			break
		}

		switch tp := tok.(type) {
		case xml.StartElement:
			if tp.Name.Local == "category" {
				var category models.Category
				err := decoder.DecodeElement(&category, &tp)
				if err != nil {
					log.Printf("error decode element: %v", err)
					return nil, err
				}
				result = append(result, &category)
			}
		}
	}

	return result, nil
}
