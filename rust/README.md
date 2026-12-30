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

`client_version`, `chain_id`, `block_number`, `gas_price`,
`max_priority_fee_per_gas`, `fee_history`, `net_version`, `syncing`,
`get_logs`, `get_balance`, `get_transaction_count`, `get_code`,
`get_storage_at`, `get_block_by_number`, `get_block_by_hash`,
`get_block_transaction_count`, `get_transaction_by_block_and_index`,
`get_transaction_by_hash`, `get_transaction_receipt`, `estimate_gas`,
`call_contract`, `send_raw_transaction`, `net_listening`, `txpool_status`,
`protocol_version`, `accounts`, plus the `parse_hex_u128`, `wei_to_ether`,
`is_address`, `has_hex_prefix`, `strip_hex_prefix` and `hex_byte_length`
helpers.
