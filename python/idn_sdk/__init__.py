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

__all__ = ["IdnClient", "IdnError", "Wei", "is_address"]
__version__ = "0.1.0"
