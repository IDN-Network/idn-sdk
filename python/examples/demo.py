"""Demo: read IDN chain state with the Python SDK.

Usage:
    python examples/demo.py [RPC_URL] [ADDRESS]

Defaults to a local node at http://127.0.0.1:8545. If the node is not
reachable the demo prints a friendly message instead of a stack trace.
"""

from __future__ import annotations

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from idn_sdk import IdnClient, IdnError  # noqa: E402

DEFAULT_RPC = "http://127.0.0.1:8545"
# A well-known burn address, used only as a read-only example target.
DEFAULT_ADDRESS = "0x0000000000000000000000000000000000000000"


def main() -> int:
    rpc_url = sys.argv[1] if len(sys.argv) > 1 else DEFAULT_RPC
    address = sys.argv[2] if len(sys.argv) > 2 else DEFAULT_ADDRESS

    client = IdnClient(rpc_url)
    print(f"Connecting to IDN node: {rpc_url}\n")
    try:
        print(f"  client version : {client.client_version()}")
        print(f"  chain id       : {client.chain_id()}")
        height = client.block_number()
        print(f"  block height   : {height}")
        print(f"  gas price      : {client.gas_price().to_ether():.9f} IDN")
        balance = client.get_balance(address)
        print(f"  balance of {address[:10]}... : {balance.to_ether()} IDN")
        nonce = client.get_transaction_count(address)
        print(f"  nonce          : {nonce}")
        block = client.get_block_by_number(height)
        print(f"  latest block   : {block.get('hash')}")
        print(f"  listening      : {client.net_listening()}")
        print(f"  syncing        : {client.syncing()}")
        print(f"  tx count       : {client.get_block_transaction_count(height)}")
        print(f"  protocol       : {client.protocol_version()}")
        print(f"  accounts       : {client.accounts()}")
    except IdnError as exc:
        print(f"[!] Could not query the node: {exc}")
        print("    Start a local IDN/Besu node, or pass a reachable RPC URL.")
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
