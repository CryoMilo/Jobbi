package main

import (
	"log"
	"os"

	"jobbi/api/internal/httpapi"
	"jobbi/api/internal/store"
)

func main() {
	dsn := os.Getenv("JOBBI_DSN")
	if err := store.Migrate(dsn); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	st, err := store.Open(dsn)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer st.Close()

	r := httpapi.NewRouter(httpapi.Deps{Store: st})
	log.Println("jobbi api listening on :8080")
	log.Fatal(r.Run(":8080"))
}
