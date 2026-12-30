"""Minimal Ethereum/Besu JSON-RPC client for the IDN network.

Uses only the Python standard library (``urllib``) so the SDK has zero
runtime dependencies. The client exposes the handful of JSON-RPC methods
most commonly needed to read chain state and broadcast transactions.
"""

from __future__ import annotations

import itertools
import json
import urllib.error
import urllib.request
from typing import Any

WEI_PER_ETHER = 10**18
WEI_PER_GWEI = 10**9


def is_address(value: str) -> bool:
    """Return True if ``value`` is a 20-byte hex address, with or without 0x."""
    if not isinstance(value, str):
        return False
    body = value[2:] if value[:2].lower() == "0x" else value
    if len(body) != 40:
        return False
    return all(ch in "0123456789abcdefABCDEF" for ch in body)


class IdnError(RuntimeError):
    """Raised when the node returns a JSON-RPC error or is unreachable."""

    def __init__(self, message: str, code: int | None = None) -> None:
        super().__init__(message)
        self.code = code


class Wei(int):
    """An integer amount of wei with convenient unit conversions."""

    def to_ether(self) -> float:
        return self / WEI_PER_ETHER

    def to_gwei(self) -> float:
        return self / WEI_PER_GWEI

    @classmethod
    def from_ether(cls, ether: float | int) -> "Wei":
        return cls(int(round(float(ether) * WEI_PER_ETHER)))

    def __repr__(self) -> str:  # pragma: no cover - cosmetic
        return f"Wei({int(self)}) = {self.to_ether()} IDN"


def _to_hex(value: int) -> str:
    """Encode an integer as a 0x-prefixed hex quantity (no leading zeros)."""
    return hex(value)


def _from_hex(value: str) -> int:
    """Decode a 0x-prefixed hex quantity into an int."""
    return int(value, 16)


class IdnClient:
    """A thin JSON-RPC client for an IDN (Besu) node."""

    def __init__(self, rpc_url: str = "http://127.0.0.1:8545", timeout: float = 10.0) -> None:
        self.rpc_url = rpc_url
        self.timeout = timeout
        self._ids = itertools.count(1)

    # -- transport -----------------------------------------------------
    def _rpc(self, method: str, params: list[Any] | None = None) -> Any:
        payload = {
            "jsonrpc": "2.0",
            "id": next(self._ids),
            "method": method,
            "params": params or [],
        }
        data = json.dumps(payload).encode("utf-8")
        req = urllib.request.Request(
            self.rpc_url, data=data, headers={"Content-Type": "application/json"}
        )
        try:
            with urllib.request.urlopen(req, timeout=self.timeout) as resp:
                body = json.loads(resp.read().decode("utf-8"))
        except urllib.error.URLError as exc:  # network / connection failure
            raise IdnError(f"cannot reach IDN node at {self.rpc_url}: {exc}") from exc
        except json.JSONDecodeError as exc:
            raise IdnError(f"invalid JSON from node: {exc}") from exc

        if "error" in body and body["error"] is not None:
            err = body["error"]
            raise IdnError(err.get("message", "unknown RPC error"), err.get("code"))
        return body.get("result")

    # -- chain / node metadata ----------------------------------------
    def client_version(self) -> str:
        """Return the node software version (``web3_clientVersion``)."""
        return self._rpc("web3_clientVersion")

    def chain_id(self) -> int:
        """Return the EIP-155 chain id (``eth_chainId``)."""
        return _from_hex(self._rpc("eth_chainId"))

    def block_number(self) -> int:
        """Return the latest block height (``eth_blockNumber``)."""
        return _from_hex(self._rpc("eth_blockNumber"))

    def gas_price(self) -> Wei:
        """Return the current gas price in wei (``eth_gasPrice``)."""
        return Wei(_from_hex(self._rpc("eth_gasPrice")))

    def max_priority_fee_per_gas(self) -> Wei:
        """Return the suggested EIP-1559 tip in wei (``eth_maxPriorityFeePerGas``)."""
        return Wei(_from_hex(self._rpc("eth_maxPriorityFeePerGas")))

    def fee_history(
        self,
        block_count: int,
        newest_block: int | str = "latest",
        reward_percentiles: list[float] | None = None,
    ) -> dict:
        """Return historical fee data (``eth_feeHistory``)."""
        if block_count <= 0:
            raise ValueError("block_count must be positive")
        tag = newest_block if isinstance(newest_block, str) else _to_hex(newest_block)
        percentiles = list(reward_percentiles or [])
        return self._rpc("eth_feeHistory", [_to_hex(block_count), tag, percentiles])

    def peer_count(self) -> int:
        """Return the number of connected peers (``net_peerCount``)."""
        return _from_hex(self._rpc("net_peerCount"))

    def net_version(self) -> str:
        """Return the network id as a decimal string (``net_version``)."""
        return str(self._rpc("net_version"))

    def protocol_version(self) -> str:
        """Return the Ethereum protocol version (``eth_protocolVersion``)."""
        return str(self._rpc("eth_protocolVersion"))

    def accounts(self) -> list:
        """Return unlocked accounts advertised by the node (``eth_accounts``)."""
        result = self._rpc("eth_accounts")
        return list(result or [])

    def syncing(self):
        """Return sync progress, or ``False`` when the node is fully synced."""
        return self._rpc("eth_syncing")

    def get_logs(self, log_filter: dict) -> list:
        """Return logs matching a filter object (``eth_getLogs``)."""
        return self._rpc("eth_getLogs", [log_filter])

    # -- account state -------------------------------------------------
    def get_balance(self, address: str, block: str = "latest") -> Wei:
        """Return an account balance in wei (``eth_getBalance``)."""
        return Wei(_from_hex(self._rpc("eth_getBalance", [address, block])))

    def get_transaction_count(self, address: str, block: str = "latest") -> int:
        """Return the account nonce (``eth_getTransactionCount``)."""
        return _from_hex(self._rpc("eth_getTransactionCount", [address, block]))

    def get_code(self, address: str, block: str = "latest") -> str:
        """Return the contract bytecode at ``address`` (``eth_getCode``)."""
        return self._rpc("eth_getCode", [address, block])

    # -- blocks / transactions ----------------------------------------
    def get_block_by_number(self, number: int | str = "latest", full_tx: bool = False) -> dict:
        """Return a block by number or tag (``eth_getBlockByNumber``)."""
        tag = number if isinstance(number, str) else _to_hex(number)
        return self._rpc("eth_getBlockByNumber", [tag, full_tx])

    def get_block_by_hash(self, block_hash: str, full_tx: bool = False) -> dict:
        """Return a block by hash (``eth_getBlockByHash``)."""
        return self._rpc("eth_getBlockByHash", [block_hash, full_tx])

    def get_block_transaction_count(self, number: int | str = "latest") -> int:
        """Return the number of transactions in a block (``eth_getBlockTransactionCountByNumber``)."""
        tag = number if isinstance(number, str) else _to_hex(number)
        return _from_hex(self._rpc("eth_getBlockTransactionCountByNumber", [tag]))

    def get_transaction_by_block_and_index(
        self, number: int | str, index: int | str
    ) -> dict | None:
        """Return a transaction by block number and index, or ``None`` if missing."""
        tag = number if isinstance(number, str) else _to_hex(number)
        idx = index if isinstance(index, str) else _to_hex(index)
        return self._rpc("eth_getTransactionByBlockNumberAndIndex", [tag, idx])

    def get_transaction_by_hash(self, tx_hash: str) -> dict | None:
        """Return a transaction by hash, or ``None`` if unknown (``eth_getTransactionByHash``)."""
        return self._rpc("eth_getTransactionByHash", [tx_hash])

    def get_transaction_receipt(self, tx_hash: str) -> dict | None:
        """Return a transaction receipt, or ``None`` if not yet mined."""
        return self._rpc("eth_getTransactionReceipt", [tx_hash])

    def get_storage_at(self, address: str, slot: int | str, block: str = "latest") -> str:
        """Return the 32-byte storage word at ``slot`` (``eth_getStorageAt``)."""
        slot_hex = slot if isinstance(slot, str) else _to_hex(slot)
        return self._rpc("eth_getStorageAt", [address, slot_hex, block])

    def estimate_gas(self, tx: dict) -> int:
        """Estimate gas for a call object (``eth_estimateGas``)."""
        return _from_hex(self._rpc("eth_estimateGas", [tx]))

    def call(self, tx: dict, block: str = "latest") -> str:
        """Execute a read-only message call (``eth_call``)."""
        return self._rpc("eth_call", [tx, block])

    def send_raw_transaction(self, signed_tx_hex: str) -> str:
        """Broadcast a signed transaction, returning its hash."""
        return self._rpc("eth_sendRawTransaction", [signed_tx_hex])

    def net_listening(self) -> bool:
        """Return whether the node is listening for peers (``net_listening``)."""
        return bool(self._rpc("net_listening"))

    def txpool_status(self) -> dict:
        """Return pending/queued pool counts as hex quantities (``txpool_status``)."""
        return self._rpc("txpool_status")
