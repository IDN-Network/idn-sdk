"""Hex helpers shared by the Python SDK and its examples."""

from __future__ import annotations


def has_hex_prefix(value: str) -> bool:
    """Return True if ``value`` starts with ``0x`` or ``0X``."""
    return isinstance(value, str) and len(value) >= 2 and value[0] == "0" and value[1] in "xX"


def strip_hex_prefix(value: str) -> str:
    """Return ``value`` without a leading ``0x`` prefix."""
    return value[2:] if has_hex_prefix(value) else value


def ensure_hex_prefix(value: str) -> str:
    """Return ``value`` with a leading ``0x`` prefix."""
    return value if has_hex_prefix(value) else "0x" + value


def is_hex(value: str, *, even: bool = True) -> bool:
    """Return True if ``value`` is hexadecimal, optionally requiring even length."""
    if not isinstance(value, str):
        return False
    body = strip_hex_prefix(value)
    if not body or (even and len(body) % 2 != 0):
        return False
    return all(ch in "0123456789abcdefABCDEF" for ch in body)


def hex_byte_length(value: str) -> int:
    """Return the decoded byte length of an even-length hex string."""
    body = strip_hex_prefix(value)
    if len(body) % 2 != 0 or not is_hex(value):
        raise ValueError("hex value must have even length")
    return len(body) // 2
