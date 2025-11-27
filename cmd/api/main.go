package main

import (
    "log"

    "nova-bank/internal/server"
    "nova-bank/internal/storage"
)

func main() {
    store := storage.NewMemoryStore()
    api := server.NewServer(store)

    log.Println("Nova Bank API running on http://localhost:8080")
    if err := api.Start(":8080"); err != nil {
        log.Fatal(err)
    }
}
