package main

import (
	"log"
	"net/http"

	"demo-trade-account-svc/api"
	"demo-trade-account-svc/ledger"
)

func main() {
	store := ledger.NewStore()
	srv := api.NewServer(store)
	log.Println("demo-trade-account-svc listening on :9102")
	if err := http.ListenAndServe(":9102", srv); err != nil {
		log.Fatal(err)
	}
}
