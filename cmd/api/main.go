package main

import (
	"log"
	"net/http"

	"github.com/quinelatogq-bit/transaction-risk-engine/internal/server"
)

func main() {
	router := server.NewRouter()

	addr := ":8080"
	log.Println("server running on", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}
