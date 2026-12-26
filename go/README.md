# IDN SDK for Go

A lightweight, standard-library-only client for the IDN private chain (a
Hyperledger Besu network exposing the Ethereum JSON-RPC API).

## Install

```bash
go get github.com/IDN-Network/idn-sdk/go/idn
```

## Usage

```go
package main

import (
	"fmt"

	"github.com/IDN-Network/idn-sdk/go/idn"
)

func main() {
	client := idn.NewClient("http://127.0.0.1:8545")
	height, _ := client.BlockNumber()
	fmt.Println("height:", height)
}
```

## Run the demo

```bash
go run ./examples/demo http://127.0.0.1:8545
```

## Test

```bash
go test ./...
```

## API

`ClientVersion`, `ChainID`, `BlockNumber`, `GasPrice`, `NetVersion`, `Syncing`,
`GetLogs`, `GetBalance`, `GetTransactionCount`, `GetBlockByNumber`,
`SendRawTransaction`, plus the `WeiToEther` and `IsAddress` helpers.
