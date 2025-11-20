package main

import (
	"bookeeper/api"
	"fmt"
	"log"
)

func main() {
	// err := api.GetArchive()
	// if err != nil {
	// 	log.Fatal(err)
	// }
	categories, err := api.GetCategories()
	if err != nil {
		log.Fatal(err)
	}
	books, err := api.GetOffers()
	if err != nil {
		log.Fatal(err)
	}
	for i, book := range books {
		if i > 5 {
			break
		}
		fmt.Printf("%s\n", book)
		for _, category := range categories {
			if book.CategoryId == category.ID {
				fmt.Printf("Категория: %s\n\n", category.Text)
			}
		}
	}
	for i, category := range categories {
		if i > 5 {
			break
		}
		fmt.Println(category)
	}
}
