// Command demo reads IDN chain state using the Go SDK.
//
// Usage:
//
//	go run ./examples/demo [RPC_URL] [ADDRESS]
package main

import (
	"fmt"
	"os"

	"github.com/IDN-Network/idn-sdk/go/idn"
)

const (
	defaultRPC     = "http://127.0.0.1:8545"
	defaultAddress = "0x0000000000000000000000000000000000000000"
)

func main() {
	rpcURL := defaultRPC
	if len(os.Args) > 1 {
		rpcURL = os.Args[1]
	}
	address := defaultAddress
	if len(os.Args) > 2 {
		address = os.Args[2]
	}

	client := idn.NewClient(rpcURL)
	fmt.Printf("Connecting to IDN node: %s\n\n", rpcURL)

	version, err := client.ClientVersion()
	if err != nil {
		fmt.Printf("[!] Could not query the node: %v\n", err)
		fmt.Println("    Start a local IDN/Besu node, or pass a reachable RPC URL.")
		os.Exit(1)
	}
	fmt.Printf("  client version : %s\n", version)

	if id, err := client.ChainID(); err == nil {
		fmt.Printf("  chain id       : %s\n", id.String())
	}
	if height, err := client.BlockNumber(); err == nil {
		fmt.Printf("  block height   : %d\n", height)
	}
	if price, err := client.GasPrice(); err == nil {
		fmt.Printf("  gas price      : %s IDN\n", idn.WeiToEther(price).Text('f', 9))
	}
	if bal, err := client.GetBalance(address); err == nil {
		fmt.Printf("  balance        : %s IDN\n", idn.WeiToEther(bal).Text('f', 6))
	}
	if nonce, err := client.GetTransactionCount(address); err == nil {
		fmt.Printf("  nonce          : %d\n", nonce)
	}
	if listening, err := client.NetListening(); err == nil {
		fmt.Printf("  listening      : %v\n", listening)
	}
	if count, err := client.GetBlockTransactionCount("latest"); err == nil {
		fmt.Printf("  tx count       : %d\n", count)
	}
	if version, err := client.ProtocolVersion(); err == nil {
		fmt.Printf("  protocol       : %s\n", version)
	}
	if accounts, err := client.Accounts(); err == nil {
		fmt.Printf("  accounts       : %v\n", accounts)
	}
}
