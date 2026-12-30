"""IDN SDK for Python.

A lightweight, dependency-free client for the IDN private chain network,
a Hyperledger Besu-based blockchain exposing the Ethereum JSON-RPC API.

Example:
    >>> from idn_sdk import IdnClient
    >>> client = IdnClient("http://127.0.0.1:8545")
    >>> client.block_number()          # doctest: +SKIP
    12345
"""

from .client import IdnClient, IdnError, Wei, is_address
from .hexutil import ensure_hex_prefix, has_hex_prefix, hex_byte_length, is_hex, strip_hex_prefix

__all__ = [
    "IdnClient",
    "IdnError",
    "Wei",
    "is_address",
    "has_hex_prefix",
    "strip_hex_prefix",
    "ensure_hex_prefix",
    "is_hex",
    "hex_byte_length",
]
__version__ = "0.1.0"
