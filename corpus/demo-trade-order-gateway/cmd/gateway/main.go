package main

import (
	"log"
	"net/http"

	"demo-trade-order-gateway/api"
	"demo-trade-order-gateway/clients"
	"demo-trade-order-gateway/order"
)

func main() {
	svc := order.NewService(
		clients.NewAccountClient("http://127.0.0.1:9102"),
		clients.NewInventoryClient("http://127.0.0.1:9103"),
		clients.NewPaymentClient("http://127.0.0.1:9104", "http://127.0.0.1:9105"),
		clients.NewRiskClient("http://127.0.0.1:9200"),
	)
	srv := api.NewServer(svc)
	log.Println("demo-trade-order-gateway listening on :9100")
	if err := http.ListenAndServe(":9100", srv); err != nil {
		log.Fatal(err)
	}
}
