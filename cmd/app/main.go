package main

import (
	"bookeeper/api"
	"log"
)

func main() {
	err := api.GetArchive()
	if err != nil {
		log.Fatal(err)
	}
}
