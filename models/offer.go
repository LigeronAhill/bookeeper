package models

import (
	"fmt"
	"strings"
)

type Offer struct {
	ID          string `xml:"id,attr"`
	Type        string `xml:"type,attr"`
	URL         string `xml:"url"`
	CategoryId  string `xml:"categoryId"`
	Picture     string `xml:"picture"`
	Author      string `xml:"author"`
	Name        string `xml:"name"`
	Publisher   string `xml:"publisher"`
	Series      string `xml:"series"`
	Year        string `xml:"year"`
	Description string `xml:"description"`
	Age         string `xml:"age"`
	Lang        string `xml:"lang"`
}


func (o Offer) String() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Книга: %s\n", o.Name))

	if o.Author != "" {
		sb.WriteString(fmt.Sprintf("Автор: %s\n", o.Author))
	}

	if o.Publisher != "" {
		sb.WriteString(fmt.Sprintf("Издательство: %s\n", o.Publisher))
	}

	if o.Year != "" {
		sb.WriteString(fmt.Sprintf("Год издания: %s\n", o.Year))
	}

	if o.Series != "" {
		sb.WriteString(fmt.Sprintf("Серия: %s\n", o.Series))
	}

	if o.Age != "" {
		sb.WriteString(fmt.Sprintf("Возрастное ограничение: %s\n", o.Age))
	}

	if o.Lang != "" {
		sb.WriteString(fmt.Sprintf("Язык: %s\n", o.Lang))
	}

	if o.Description != "" {
		// Обрезаем длинное описание для читаемости
		desc := o.Description
		if len(desc) > 100 {
			desc = desc[:100] + "..."
		}
		sb.WriteString(fmt.Sprintf("Описание: %s\n", desc))
	}

	if o.URL != "" {
		sb.WriteString(fmt.Sprintf("URL: %s\n", o.URL))
	}

	if o.Picture != "" {
		sb.WriteString(fmt.Sprintf("Обложка: %s\n", o.Picture))
	}

	sb.WriteString(fmt.Sprintf("ID: %s\n", o.ID))
	sb.WriteString(fmt.Sprintf("Тип: %s\n", o.Type))

	if o.CategoryId != "" {
		sb.WriteString(fmt.Sprintf("ID категории: %s\n", o.CategoryId))
	}

	return sb.String()
}
