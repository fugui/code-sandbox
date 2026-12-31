package main

import (
	"fmt"

	"demo-go-trade-gateway/account"
	"demo-go-trade-gateway/inventory"
	"demo-go-trade-gateway/order"
	"demo-go-trade-gateway/payment"
)

func main() {
	svc := order.NewService(
		account.NewLedger(),
		inventory.NewStock(),
		payment.NewRouter(),
	)
	res, err := svc.PlaceOrder("alice", "SKU-KB-01", 1, "alipay")
	if err != nil {
		fmt.Printf("order failed: %v\n", err)
		return
	}
	fmt.Printf("order created: %+v\n", res)
}
