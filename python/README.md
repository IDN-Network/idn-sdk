# IDN SDK for Python

A lightweight, dependency-free client for the IDN private chain (a
Hyperledger Besu network exposing the Ethereum JSON-RPC API).

## Install

```bash
cd python
pip install -e .          # or just add idn_sdk/ to your PYTHONPATH
```

No runtime dependencies — it uses only the Python standard library.

## Usage

```python
from idn_sdk import IdnClient

client = IdnClient("http://127.0.0.1:8545")
print(client.chain_id())
print(client.block_number())
print(client.get_balance("0x0000000000000000000000000000000000000000").to_ether())
```

## Run the demo

```bash
python examples/demo.py http://127.0.0.1:8545
```

## Test

```bash
pytest -q
```

## API

| Method | JSON-RPC |
|--------|----------|
| `client_version()` | `web3_clientVersion` |
| `chain_id()` | `eth_chainId` |
| `block_number()` | `eth_blockNumber` |
| `gas_price()` | `eth_gasPrice` |
| `peer_count()` | `net_peerCount` |
| `net_version()` | `net_version` |
| `syncing()` | `eth_syncing` |
| `get_logs(filter)` | `eth_getLogs` |
| `get_balance(addr)` | `eth_getBalance` |
| `get_transaction_count(addr)` | `eth_getTransactionCount` |
| `get_code(addr)` | `eth_getCode` |
| `get_block_by_number(n)` | `eth_getBlockByNumber` |
| `get_transaction_receipt(hash)` | `eth_getTransactionReceipt` |
| `estimate_gas(tx)` | `eth_estimateGas` |
| `call(tx)` | `eth_call` |
| `send_raw_transaction(hex)` | `eth_sendRawTransaction` |
