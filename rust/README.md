# IDN SDK for Rust

A lightweight client for the IDN private chain (a Hyperledger Besu network
exposing the Ethereum JSON-RPC API), built on `ureq` and `serde_json`.

## Add to your project

```toml
[dependencies]
idn-sdk = { git = "https://github.com/IDN-Network/idn-sdk", package = "idn-sdk" }
```

## Usage

```rust
use idn_sdk::IdnClient;

fn main() -> Result<(), idn_sdk::IdnError> {
    let client = IdnClient::new("http://127.0.0.1:8545");
    println!("chain id: {}", client.chain_id()?);
    println!("height:   {}", client.block_number()?);
    Ok(())
}
```

## Run the demo

```bash
cargo run --example demo -- http://127.0.0.1:8545
```

## Test

```bash
cargo test
```

## API

`client_version`, `chain_id`, `block_number`, `gas_price`, `net_version`,
`syncing`, `get_logs`, `get_balance`, `get_transaction_count`,
`get_block_by_number`, `send_raw_transaction`, plus the `parse_hex_u128`,
`wei_to_ether` and `is_address` helpers.
