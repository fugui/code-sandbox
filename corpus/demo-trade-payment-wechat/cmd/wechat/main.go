package main

import (
	"log"
	"net/http"

	"demo-trade-payment-wechat/api"
	"demo-trade-payment-wechat/channel"
	"demo-trade-payment-wechat/settlement"
)

func main() {
	provider := channel.NewProvider()
	billing := settlement.NewClient("http://127.0.0.1:9300")
	srv := api.NewServer(provider, billing)
	log.Println("demo-trade-payment-wechat listening on :9105")
	if err := http.ListenAndServe(":9105", srv); err != nil {
		log.Fatal(err)
	}
}
