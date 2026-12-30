//! Demo: read IDN chain state with the Rust SDK.
//!
//! Usage:
//!     cargo run --example demo -- [RPC_URL] [ADDRESS]

use idn_sdk::{wei_to_ether, IdnClient};

const DEFAULT_RPC: &str = "http://127.0.0.1:8545";
const DEFAULT_ADDRESS: &str = "0x0000000000000000000000000000000000000000";

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let rpc_url = args.get(1).map(String::as_str).unwrap_or(DEFAULT_RPC);
    let address = args.get(2).map(String::as_str).unwrap_or(DEFAULT_ADDRESS);

    let client = IdnClient::new(rpc_url);
    println!("Connecting to IDN node: {rpc_url}\n");

    match client.client_version() {
        Ok(version) => println!("  client version : {version}"),
        Err(e) => {
            println!("[!] Could not query the node: {e}");
            println!("    Start a local IDN/Besu node, or pass a reachable RPC URL.");
            std::process::exit(1);
        }
    }

    if let Ok(id) = client.chain_id() {
        println!("  chain id       : {id}");
    }
    if let Ok(height) = client.block_number() {
        println!("  block height   : {height}");
    }
    if let Ok(price) = client.gas_price() {
        println!("  gas price      : {:.9} IDN", wei_to_ether(price));
    }
    if let Ok(bal) = client.get_balance(address) {
        println!("  balance        : {:.6} IDN", wei_to_ether(bal));
    }
    if let Ok(nonce) = client.get_transaction_count(address) {
        println!("  nonce          : {nonce}");
    }
    if let Ok(listening) = client.net_listening() {
        println!("  listening      : {listening}");
    }
    if let Ok(count) = client.get_block_transaction_count("latest") {
        println!("  tx count       : {count}");
    }
    if let Ok(version) = client.protocol_version() {
        println!("  protocol       : {version}");
    }
    if let Ok(accounts) = client.accounts() {
        println!("  accounts       : {accounts:?}");
    }
}
