"""Unit tests for the Python IDN SDK using a stubbed JSON-RPC transport."""

import os
import sys

sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

import pytest  # noqa: E402

from idn_sdk import IdnClient, IdnError, Wei, hex_byte_length, is_hex, strip_hex_prefix  # noqa: E402
from idn_sdk.client import WEI_PER_ETHER  # noqa: E402


class StubClient(IdnClient):
    """IdnClient whose transport returns canned results instead of HTTP."""

    def __init__(self, responses):
        super().__init__("http://stub")
        self._responses = responses
        self.calls = []

    def _rpc(self, method, params=None):
        self.calls.append((method, params or []))
        result = self._responses[method]
        if isinstance(result, Exception):
            raise result
        return result


def test_block_number_decodes_hex():
    client = StubClient({"eth_blockNumber": "0x10"})
    assert client.block_number() == 16


def test_chain_id_and_balance():
    client = StubClient({
        "eth_chainId": "0x539",  # 1337
        "eth_getBalance": hex(3 * WEI_PER_ETHER),
    })
    assert client.chain_id() == 1337
    bal = client.get_balance("0xabc")
    assert isinstance(bal, Wei)
    assert bal.to_ether() == 3.0


def test_gas_price_is_wei():
    client = StubClient({"eth_gasPrice": "0x3b9aca00"})  # 1 gwei
    price = client.gas_price()
    assert isinstance(price, Wei)
    assert int(price) == 1_000_000_000


def test_get_block_passes_tag_and_full_flag():
    client = StubClient({"eth_getBlockByNumber": {"hash": "0xdeadbeef"}})
    block = client.get_block_by_number(255, full_tx=True)
    assert block["hash"] == "0xdeadbeef"
    assert client.calls[-1] == ("eth_getBlockByNumber", ["0xff", True])


def test_send_raw_transaction_returns_hash():
    client = StubClient({"eth_sendRawTransaction": "0xhash"})
    assert client.send_raw_transaction("0xsigned") == "0xhash"


def test_rpc_error_propagates():
    client = StubClient({"eth_blockNumber": IdnError("bad request", code=-32600)})
    with pytest.raises(IdnError):
        client.block_number()


def test_wei_from_ether_roundtrip():
    assert int(Wei.from_ether(1.5)) == 3 * WEI_PER_ETHER // 2


def test_block_and_transaction_lookups():
    client = StubClient({
        "eth_getBlockByHash": {"hash": "0xabc"},
        "eth_getBlockTransactionCountByNumber": "0x3",
        "eth_getTransactionByBlockNumberAndIndex": {"hash": "0xaaa"},
        "eth_getTransactionByHash": {"hash": "0xdef"},
        "eth_getStorageAt": "0x" + "00" * 31 + "2a",
        "net_listening": True,
        "txpool_status": {"pending": "0x1", "queued": "0x0"},
    })
    assert client.get_block_by_hash("0xabc", full_tx=True)["hash"] == "0xabc"
    assert client.calls[-1] == ("eth_getBlockByHash", ["0xabc", True])
    assert client.get_block_transaction_count(16) == 3
    assert client.calls[-1] == ("eth_getBlockTransactionCountByNumber", ["0x10"])
    assert client.get_transaction_by_block_and_index(16, 1)["hash"] == "0xaaa"
    assert client.calls[-1] == ("eth_getTransactionByBlockNumberAndIndex", ["0x10", "0x1"])
    assert client.get_transaction_by_hash("0xdef")["hash"] == "0xdef"
    assert client.get_storage_at("0xabc", 1).endswith("2a")
    assert client.calls[-1] == ("eth_getStorageAt", ["0xabc", "0x1", "latest"])
    assert client.net_listening() is True
    assert client.txpool_status()["pending"] == "0x1"


def test_protocol_version_and_accounts():
    client = StubClient({
        "eth_protocolVersion": "0x41",
        "eth_accounts": ["0xabc"],
    })
    assert client.protocol_version() == "0x41"
    assert client.accounts() == ["0xabc"]


def test_hex_helpers():
    assert strip_hex_prefix("0xabcd") == "abcd"
    assert is_hex("0xabcd")
    assert not is_hex("0xabc")
    assert not is_hex("0xzz")
    assert hex_byte_length("0xabcd") == 2
