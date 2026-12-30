//! IDN SDK for Rust.
//!
//! A lightweight client for the IDN private chain network, a Hyperledger
//! Besu-based blockchain exposing the Ethereum JSON-RPC API.
//!
//! ```no_run
//! use idn_sdk::IdnClient;
//!
//! let client = IdnClient::new("http://127.0.0.1:8545");
//! let height = client.block_number()?;
//! println!("height = {height}");
//! # Ok::<(), idn_sdk::IdnError>(())
//! ```

use std::fmt;
use std::sync::atomic::{AtomicI64, Ordering};
use std::time::Duration;

use serde_json::{json, Value};

/// Errors returned by the SDK.
#[derive(Debug)]
pub enum IdnError {
    /// The node was unreachable or the HTTP request failed.
    Transport(String),
    /// The node returned a JSON-RPC error object.
    Rpc { code: i64, message: String },
    /// A result could not be decoded into the expected shape.
    Decode(String),
}

impl fmt::Display for IdnError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            IdnError::Transport(m) => write!(f, "transport error: {m}"),
            IdnError::Rpc { code, message } => write!(f, "rpc error {code}: {message}"),
            IdnError::Decode(m) => write!(f, "decode error: {m}"),
        }
    }
}

impl std::error::Error for IdnError {}

/// Number of wei in one IDN (ether).
pub const WEI_PER_ETHER: f64 = 1e18;

/// A thin JSON-RPC client for an IDN (Besu) node.
pub struct IdnClient {
    rpc_url: String,
    agent: ureq::Agent,
    next_id: AtomicI64,
}

impl IdnClient {
    /// Create a client targeting `rpc_url`, e.g. `http://127.0.0.1:8545`.
    pub fn new(rpc_url: impl Into<String>) -> Self {
        let agent = ureq::AgentBuilder::new()
            .timeout(Duration::from_secs(10))
            .build();
        IdnClient {
            rpc_url: rpc_url.into(),
            agent,
            next_id: AtomicI64::new(0),
        }
    }

    /// Perform a single JSON-RPC call and return the `result` value.
    fn call(&self, method: &str, params: Value) -> Result<Value, IdnError> {
        let id = self.next_id.fetch_add(1, Ordering::SeqCst) + 1;
        let body = json!({
            "jsonrpc": "2.0",
            "id": id,
            "method": method,
            "params": params,
        });

        let resp: Value = self
            .agent
            .post(&self.rpc_url)
            .send_json(body)
            .map_err(|e| IdnError::Transport(format!("cannot reach {}: {e}", self.rpc_url)))?
            .into_json()
            .map_err(|e| IdnError::Decode(e.to_string()))?;

        if let Some(err) = resp.get("error") {
            if !err.is_null() {
                let code = err.get("code").and_then(Value::as_i64).unwrap_or(0);
                let message = err
                    .get("message")
                    .and_then(Value::as_str)
                    .unwrap_or("unknown rpc error")
                    .to_string();
                return Err(IdnError::Rpc { code, message });
            }
        }

        resp.get("result")
            .cloned()
            .ok_or_else(|| IdnError::Decode("missing result field".into()))
    }

    fn call_hex_u128(&self, method: &str, params: Value) -> Result<u128, IdnError> {
        let raw = self.call(method, params)?;
        let s = raw
            .as_str()
            .ok_or_else(|| IdnError::Decode("expected hex string".into()))?;
        parse_hex_u128(s)
    }

    /// `web3_clientVersion`: the node software version.
    pub fn client_version(&self) -> Result<String, IdnError> {
        let raw = self.call("web3_clientVersion", json!([]))?;
        raw.as_str()
            .map(str::to_string)
            .ok_or_else(|| IdnError::Decode("expected string".into()))
    }

    /// `eth_chainId`: the EIP-155 chain id.
    pub fn chain_id(&self) -> Result<u128, IdnError> {
        self.call_hex_u128("eth_chainId", json!([]))
    }

    /// `eth_blockNumber`: the latest block height.
    pub fn block_number(&self) -> Result<u128, IdnError> {
        self.call_hex_u128("eth_blockNumber", json!([]))
    }

    /// `eth_gasPrice`: the current gas price in wei.
    pub fn gas_price(&self) -> Result<u128, IdnError> {
        self.call_hex_u128("eth_gasPrice", json!([]))
    }

    /// `eth_maxPriorityFeePerGas`: the suggested EIP-1559 tip in wei.
    pub fn max_priority_fee_per_gas(&self) -> Result<u128, IdnError> {
        self.call_hex_u128("eth_maxPriorityFeePerGas", json!([]))
    }

    /// `eth_feeHistory`: historical fee data for `block_count` blocks ending
    /// at `newest_block` (a block tag such as `"latest"` or a hex quantity).
    pub fn fee_history(
        &self,
        block_count: u64,
        newest_block: &str,
        reward_percentiles: &[f64],
    ) -> Result<Value, IdnError> {
        let count = format!("0x{block_count:x}");
        let params = json!([count, newest_block, reward_percentiles]);
        self.call("eth_feeHistory", params)
    }

    /// `net_version`: the network id as a decimal string.
    pub fn net_version(&self) -> Result<String, IdnError> {
        let raw = self.call("net_version", json!([]))?;
        raw.as_str()
            .map(str::to_string)
            .ok_or_else(|| IdnError::Decode("expected string".into()))
    }

    /// `eth_protocolVersion`: the Ethereum protocol version string.
    pub fn protocol_version(&self) -> Result<String, IdnError> {
        let raw = self.call("eth_protocolVersion", json!([]))?;
        raw.as_str()
            .map(str::to_string)
            .ok_or_else(|| IdnError::Decode("expected string".into()))
    }

    /// `eth_accounts`: unlocked accounts advertised by the node.
    pub fn accounts(&self) -> Result<Vec<String>, IdnError> {
        let raw = self.call("eth_accounts", json!([]))?;
        let Some(items) = raw.as_array() else {
            return Err(IdnError::Decode("expected account array".into()));
        };
        items
            .iter()
            .map(|item| {
                item.as_str()
                    .map(str::to_string)
                    .ok_or_else(|| IdnError::Decode("expected account string".into()))
            })
            .collect()
    }

    /// `eth_syncing`: `false` when synced, otherwise a progress object.
    pub fn syncing(&self) -> Result<Value, IdnError> {
        self.call("eth_syncing", json!([]))
    }

    /// `eth_getLogs`: logs matching the supplied filter object.
    pub fn get_logs(&self, filter: Value) -> Result<Value, IdnError> {
        self.call("eth_getLogs", json!([filter]))
    }

    /// `eth_getBalance`: an account balance in wei at the latest block.
    pub fn get_balance(&self, address: &str) -> Result<u128, IdnError> {
        self.call_hex_u128("eth_getBalance", json!([address, "latest"]))
    }

    /// `eth_getTransactionCount`: the account nonce at the latest block.
    pub fn get_transaction_count(&self, address: &str) -> Result<u128, IdnError> {
        self.call_hex_u128("eth_getTransactionCount", json!([address, "latest"]))
    }

    /// `eth_getCode`: the contract bytecode at `address` in the latest block.
    pub fn get_code(&self, address: &str) -> Result<String, IdnError> {
        let raw = self.call("eth_getCode", json!([address, "latest"]))?;
        raw.as_str()
            .map(str::to_string)
            .ok_or_else(|| IdnError::Decode("expected hex string".into()))
    }

    /// `eth_getBlockByNumber`: a block as a raw JSON value.
    pub fn get_block_by_number(&self, tag: &str, full_tx: bool) -> Result<Value, IdnError> {
        self.call("eth_getBlockByNumber", json!([tag, full_tx]))
    }

    /// `eth_getBlockByHash`: a block as a raw JSON value.
    pub fn get_block_by_hash(&self, block_hash: &str, full_tx: bool) -> Result<Value, IdnError> {
        self.call("eth_getBlockByHash", json!([block_hash, full_tx]))
    }

    /// `eth_getBlockTransactionCountByNumber`: the transaction count of a block.
    pub fn get_block_transaction_count(&self, tag: &str) -> Result<u128, IdnError> {
        self.call_hex_u128("eth_getBlockTransactionCountByNumber", json!([tag]))
    }

    /// `eth_getTransactionByBlockNumberAndIndex`: a transaction, or `null`.
    pub fn get_transaction_by_block_and_index(
        &self,
        tag: &str,
        index: u64,
    ) -> Result<Value, IdnError> {
        self.call(
            "eth_getTransactionByBlockNumberAndIndex",
            json!([tag, format!("0x{index:x}")]),
        )
    }

    /// `eth_getTransactionByHash`: a transaction as a raw JSON value, or `null`.
    pub fn get_transaction_by_hash(&self, tx_hash: &str) -> Result<Value, IdnError> {
        self.call("eth_getTransactionByHash", json!([tx_hash]))
    }

    /// `eth_getTransactionReceipt`: a receipt as a raw JSON value, or `null`.
    pub fn get_transaction_receipt(&self, tx_hash: &str) -> Result<Value, IdnError> {
        self.call("eth_getTransactionReceipt", json!([tx_hash]))
    }

    /// `eth_getStorageAt`: the 32-byte storage word at `slot` in the latest block.
    pub fn get_storage_at(&self, address: &str, slot: &str) -> Result<String, IdnError> {
        let raw = self.call("eth_getStorageAt", json!([address, slot, "latest"]))?;
        raw.as_str()
            .map(str::to_string)
            .ok_or_else(|| IdnError::Decode("expected hex string".into()))
    }

    /// `eth_estimateGas`: estimated gas for a call object.
    pub fn estimate_gas(&self, tx: Value) -> Result<u128, IdnError> {
        self.call_hex_u128("eth_estimateGas", json!([tx]))
    }

    /// `eth_call`: execute a read-only message call at the latest block.
    pub fn call_contract(&self, tx: Value) -> Result<String, IdnError> {
        let raw = self.call("eth_call", json!([tx, "latest"]))?;
        raw.as_str()
            .map(str::to_string)
            .ok_or_else(|| IdnError::Decode("expected hex string".into()))
    }

    /// `eth_sendRawTransaction`: broadcast a signed transaction, returning its hash.
    pub fn send_raw_transaction(&self, signed_tx_hex: &str) -> Result<String, IdnError> {
        let raw = self.call("eth_sendRawTransaction", json!([signed_tx_hex]))?;
        raw.as_str()
            .map(str::to_string)
            .ok_or_else(|| IdnError::Decode("expected hash string".into()))
    }

    /// `net_listening`: whether the node is listening for peers.
    pub fn net_listening(&self) -> Result<bool, IdnError> {
        let raw = self.call("net_listening", json!([]))?;
        raw.as_bool()
            .ok_or_else(|| IdnError::Decode("expected boolean".into()))
    }

    /// `txpool_status`: pending and queued transaction counts.
    pub fn txpool_status(&self) -> Result<Value, IdnError> {
        self.call("txpool_status", json!([]))
    }
}

/// Parse a `0x`-prefixed hex quantity into a `u128`.
pub fn parse_hex_u128(s: &str) -> Result<u128, IdnError> {
    let trimmed = s
        .strip_prefix("0x")
        .or_else(|| s.strip_prefix("0X"))
        .unwrap_or(s);
    u128::from_str_radix(trimmed, 16).map_err(|e| IdnError::Decode(e.to_string()))
}

/// Convert a wei amount into a float number of IDN (ether).
pub fn wei_to_ether(wei: u128) -> f64 {
    wei as f64 / WEI_PER_ETHER
}

/// Return true if `value` starts with `0x` or `0X`.
pub fn has_hex_prefix(value: &str) -> bool {
    value.len() >= 2 && value.as_bytes()[0] == b'0' && matches!(value.as_bytes()[1], b'x' | b'X')
}

/// Return `value` without a leading `0x` prefix.
pub fn strip_hex_prefix(value: &str) -> &str {
    value
        .strip_prefix("0x")
        .or_else(|| value.strip_prefix("0X"))
        .unwrap_or(value)
}

/// Return the decoded byte length of an even-length hex string.
pub fn hex_byte_length(value: &str) -> Result<usize, IdnError> {
    let body = strip_hex_prefix(value);
    if body.is_empty() || body.len() % 2 != 0 || !body.bytes().all(|b| b.is_ascii_hexdigit()) {
        return Err(IdnError::Decode("hex value must have even length".into()));
    }
    Ok(body.len() / 2)
}

/// Return true if `value` is a 20-byte hex address, with or without a `0x` prefix.
pub fn is_address(value: &str) -> bool {
    let body = value
        .strip_prefix("0x")
        .or_else(|| value.strip_prefix("0X"))
        .unwrap_or(value);
    body.len() == 40 && body.bytes().all(|b| b.is_ascii_hexdigit())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parse_hex_quantities() {
        assert_eq!(parse_hex_u128("0x10").unwrap(), 16);
        assert_eq!(parse_hex_u128("0x539").unwrap(), 1337);
        assert_eq!(parse_hex_u128("0").unwrap(), 0);
    }

    #[test]
    fn rejects_bad_hex() {
        assert!(parse_hex_u128("0xzz").is_err());
    }

    #[test]
    fn wei_conversion() {
        assert_eq!(wei_to_ether(3_000_000_000_000_000_000u128), 3.0);
    }

    #[test]
    fn hex_prefix_helpers() {
        assert!(has_hex_prefix("0xab"));
        assert!(!has_hex_prefix("ab"));
        assert_eq!(strip_hex_prefix("0Xab"), "ab");
    }

    #[test]
    fn hex_length() {
        assert_eq!(hex_byte_length("0xabcd").unwrap(), 2);
        assert!(hex_byte_length("0xabc").is_err());
    }
}
