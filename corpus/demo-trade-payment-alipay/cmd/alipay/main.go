package main

import (
	"log"
	"net/http"

	"demo-trade-payment-alipay/api"
	"demo-trade-payment-alipay/channel"
	"demo-trade-payment-alipay/settlement"
)

func main() {
	provider := channel.NewProvider()
	billing := settlement.NewClient("http://127.0.0.1:9300")
	srv := api.NewServer(provider, billing)
	log.Println("demo-trade-payment-alipay listening on :9104")
	if err := http.ListenAndServe(":9104", srv); err != nil {
		log.Fatal(err)
	}
}
