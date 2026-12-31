package main

import (
	"fmt"
	"os"

	"demo-trade-cli/client"
	"demo-trade-cli/commands"
)

func main() {
	cfg := client.LoadDefaultConfig()
	gw := client.NewGatewayClient(cfg)
	if len(os.Args) > 1 && os.Args[1] == "batch" {
		fmt.Println(commands.RunBatch(gw, 4))
		return
	}
	fmt.Println(commands.PlaceSampleOrder(gw, "alice", "SKU-KB-01", 1, "alipay"))
}
