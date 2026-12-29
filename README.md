# IDN SDK

Lightweight, multi-language SDKs for the **IDN private chain network** — a
[Hyperledger Besu](https://github.com/hyperledger/besu)-based blockchain that
exposes the standard Ethereum JSON-RPC API. Because IDN speaks JSON-RPC, these
SDKs are thin, dependency-light clients you can drop into any service.

## Languages

| Language | Path | Runtime deps | Status |
|----------|------|--------------|--------|
| Python | [`python/`](python/) | none (stdlib only) | tested |
| Go | [`go/`](go/) | none (stdlib only) | tested |
| Rust | [`rust/`](rust/) | `ureq`, `serde_json` | tested |

Each SDK ships a matching `examples/` demo and a README with install and usage.

## What the SDKs cover

A common core of read and broadcast JSON-RPC methods:

- Node / chain metadata: `web3_clientVersion`, `eth_chainId`, `eth_blockNumber`, `eth_gasPrice`, `net_version`, `eth_syncing`, `net_listening`, `txpool_status`
- Fees: `eth_maxPriorityFeePerGas`, `eth_feeHistory`
- Logs: `eth_getLogs`
- Account state: `eth_getBalance`, `eth_getTransactionCount`, `eth_getCode`, `eth_getStorageAt`
- Blocks & transactions: `eth_getBlockByNumber`, `eth_getBlockByHash`, `eth_getBlockTransactionCountByNumber`, `eth_getTransactionByHash`, `eth_getTransactionReceipt`, `eth_estimateGas`, `eth_call`
- Broadcast: `eth_sendRawTransaction`

All three expose the same conceptual surface, so switching languages is
straightforward. Amounts are returned in wei with a `wei -> IDN` helper.

## Quickstart

```bash
# Python
cd python && python examples/demo.py http://127.0.0.1:8545

# Go
cd go && go run ./examples/demo http://127.0.0.1:8545

# Rust
cd rust && cargo run --example demo -- http://127.0.0.1:8545
```

Point the demos at any IDN/Besu JSON-RPC endpoint. With no reachable node they
print a friendly message rather than crashing.

## Scope

These SDKs focus on reading chain state and broadcasting already-signed
transactions. Transaction signing (secp256k1, RLP, EIP-155) is intentionally
left to dedicated libraries so the SDKs stay small and auditable.

## License

MIT — see [`LICENSE`](LICENSE).
