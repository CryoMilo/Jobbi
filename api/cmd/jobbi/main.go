package main

import (
	"log"

	"jobbi/api/internal/httpapi"
)

func main() {
	r := httpapi.NewRouter(httpapi.Deps{})
	log.Println("jobbi api listening on :8080")
	log.Fatal(r.Run(":8080"))
}
