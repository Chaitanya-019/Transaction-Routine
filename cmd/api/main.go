package main

import (
	"log"
	"net/http"
	"transactions/internal/handler"
	"transactions/internal/service"
	"transactions/internal/store"
)

func main() {
	db := store.New()
	svc := service.New(db)
	h := handler.New(svc)
	h.Register()

	addr := ":8081"
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
