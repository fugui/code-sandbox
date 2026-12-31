package main

import (
	"log"
	"net/http"

	"demo-trade-inventory-svc/api"
	"demo-trade-inventory-svc/stock"
)

func main() {
	wh := stock.NewWarehouse()
	srv := api.NewServer(wh)
	log.Println("demo-trade-inventory-svc listening on :9103")
	if err := http.ListenAndServe(":9103", srv); err != nil {
		log.Fatal(err)
	}
}
