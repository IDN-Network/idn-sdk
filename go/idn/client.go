// Package idn is a lightweight client for the IDN private chain network,
// a Hyperledger Besu-based blockchain exposing the Ethereum JSON-RPC API.
//
// It depends only on the Go standard library.
package idn

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"sync/atomic"
	"time"
)

// Client is a thin JSON-RPC client for an IDN (Besu) node.
type Client struct {
	rpcURL string
	http   *http.Client
	nextID int64
}

// NewClient returns a Client targeting rpcURL (e.g. "http://127.0.0.1:8545").
func NewClient(rpcURL string) *Client {
	return &Client{
		rpcURL: rpcURL,
		http:   &http.Client{Timeout: 10 * time.Second},
	}
}

type rpcRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      int64         `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string {
	return fmt.Sprintf("idn rpc error %d: %s", e.Code, e.Message)
}

type rpcResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

// call performs a single JSON-RPC request and unmarshals the result.
func (c *Client) call(method string, params []interface{}, out interface{}) error {
	if params == nil {
		params = []interface{}{}
	}
	reqBody, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		ID:      atomic.AddInt64(&c.nextID, 1),
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}

	resp, err := c.http.Post(c.rpcURL, "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("cannot reach IDN node at %s: %w", c.rpcURL, err)
	}
	defer resp.Body.Close()

	var parsed rpcResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	if parsed.Error != nil {
		return parsed.Error
	}
	if out != nil {
		if err := json.Unmarshal(parsed.Result, out); err != nil {
			return fmt.Errorf("unmarshal result: %w", err)
		}
	}
	return nil
}

// hexBigInt decodes a 0x-prefixed hex quantity into a *big.Int.
func hexBigInt(s string) (*big.Int, error) {
	n := new(big.Int)
	if _, ok := n.SetString(trim0x(s), 16); !ok {
		return nil, fmt.Errorf("invalid hex quantity %q", s)
	}
	return n, nil
}

func trim0x(s string) string {
	if len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		return s[2:]
	}
	return s
}

// ClientVersion returns the node software version (web3_clientVersion).
func (c *Client) ClientVersion() (string, error) {
	var out string
	err := c.call("web3_clientVersion", nil, &out)
	return out, err
}

// ChainID returns the EIP-155 chain id (eth_chainId).
func (c *Client) ChainID() (*big.Int, error) {
	var hex string
	if err := c.call("eth_chainId", nil, &hex); err != nil {
		return nil, err
	}
	return hexBigInt(hex)
}

// BlockNumber returns the latest block height (eth_blockNumber).
func (c *Client) BlockNumber() (uint64, error) {
	var hex string
	if err := c.call("eth_blockNumber", nil, &hex); err != nil {
		return 0, err
	}
	n, err := hexBigInt(hex)
	if err != nil {
		return 0, err
	}
	return n.Uint64(), nil
}

// GasPrice returns the current gas price in wei (eth_gasPrice).
func (c *Client) GasPrice() (*big.Int, error) {
	var hex string
	if err := c.call("eth_gasPrice", nil, &hex); err != nil {
		return nil, err
	}
	return hexBigInt(hex)
}

// MaxPriorityFeePerGas returns the suggested EIP-1559 tip in wei
// (eth_maxPriorityFeePerGas).
func (c *Client) MaxPriorityFeePerGas() (*big.Int, error) {
	var hex string
	if err := c.call("eth_maxPriorityFeePerGas", nil, &hex); err != nil {
		return nil, err
	}
	return hexBigInt(hex)
}

// FeeHistory is the result of eth_feeHistory. Quantities are kept as the
// 0x-prefixed hex strings returned by the node.
type FeeHistory struct {
	OldestBlock   string     `json:"oldestBlock"`
	BaseFeePerGas []string   `json:"baseFeePerGas"`
	GasUsedRatio  []float64  `json:"gasUsedRatio"`
	Reward        [][]string `json:"reward,omitempty"`
}

// FeeHistory returns historical fee data for blockCount blocks ending at
// newestBlock (eth_feeHistory). An empty newestBlock defaults to "latest".
func (c *Client) FeeHistory(blockCount uint64, newestBlock string, rewardPercentiles []float64) (*FeeHistory, error) {
	if blockCount == 0 {
		return nil, fmt.Errorf("blockCount must be positive")
	}
	if newestBlock == "" {
		newestBlock = "latest"
	}
	if rewardPercentiles == nil {
		rewardPercentiles = []float64{}
	}
	params := []interface{}{fmt.Sprintf("0x%x", blockCount), newestBlock, rewardPercentiles}
	var out FeeHistory
	if err := c.call("eth_feeHistory", params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// NetVersion returns the network id as a decimal string (net_version).
func (c *Client) NetVersion() (string, error) {
	var out string
	err := c.call("net_version", nil, &out)
	return out, err
}

// ProtocolVersion returns the Ethereum protocol version (eth_protocolVersion).
func (c *Client) ProtocolVersion() (string, error) {
	var out string
	err := c.call("eth_protocolVersion", nil, &out)
	return out, err
}

// Accounts returns unlocked accounts advertised by the node (eth_accounts).
func (c *Client) Accounts() ([]string, error) {
	var out []string
	err := c.call("eth_accounts", nil, &out)
	if out == nil {
		out = []string{}
	}
	return out, err
}

// Syncing returns the raw eth_syncing result. It is the boolean false when the
// node is fully synced, otherwise a JSON object describing sync progress.
func (c *Client) Syncing() (interface{}, error) {
	var out interface{}
	err := c.call("eth_syncing", nil, &out)
	return out, err
}

// GetLogs returns logs matching the given filter object (eth_getLogs).
func (c *Client) GetLogs(filter map[string]interface{}) ([]map[string]interface{}, error) {
	var out []map[string]interface{}
	err := c.call("eth_getLogs", []interface{}{filter}, &out)
	return out, err
}

// GetBalance returns an account balance in wei (eth_getBalance).
func (c *Client) GetBalance(address string) (*big.Int, error) {
	var hex string
	if err := c.call("eth_getBalance", []interface{}{address, "latest"}, &hex); err != nil {
		return nil, err
	}
	return hexBigInt(hex)
}

// GetTransactionCount returns the account nonce (eth_getTransactionCount).
func (c *Client) GetTransactionCount(address string) (uint64, error) {
	var hex string
	if err := c.call("eth_getTransactionCount", []interface{}{address, "latest"}, &hex); err != nil {
		return 0, err
	}
	n, err := hexBigInt(hex)
	if err != nil {
		return 0, err
	}
	return n.Uint64(), nil
}

// GetCode returns the contract bytecode at address (eth_getCode).
func (c *Client) GetCode(address string) (string, error) {
	var out string
	err := c.call("eth_getCode", []interface{}{address, "latest"}, &out)
	return out, err
}

// GetBlockByNumber returns a block as a decoded JSON map (eth_getBlockByNumber).
func (c *Client) GetBlockByNumber(tag string, fullTx bool) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := c.call("eth_getBlockByNumber", []interface{}{tag, fullTx}, &out)
	return out, err
}

// GetBlockByHash returns a block as a decoded JSON map (eth_getBlockByHash).
func (c *Client) GetBlockByHash(blockHash string, fullTx bool) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := c.call("eth_getBlockByHash", []interface{}{blockHash, fullTx}, &out)
	return out, err
}

// GetBlockTransactionCount returns the number of transactions in a block
// (eth_getBlockTransactionCountByNumber). An empty tag defaults to "latest".
func (c *Client) GetBlockTransactionCount(tag string) (uint64, error) {
	if tag == "" {
		tag = "latest"
	}
	var hex string
	if err := c.call("eth_getBlockTransactionCountByNumber", []interface{}{tag}, &hex); err != nil {
		return 0, err
	}
	n, err := hexBigInt(hex)
	if err != nil {
		return 0, err
	}
	return n.Uint64(), nil
}

// GetTransactionByBlockAndIndex returns a transaction by block tag and index
// (eth_getTransactionByBlockNumberAndIndex). Empty tag defaults to "latest".
func (c *Client) GetTransactionByBlockAndIndex(tag string, index uint64) (map[string]interface{}, error) {
	if tag == "" {
		tag = "latest"
	}
	var out map[string]interface{}
	err := c.call("eth_getTransactionByBlockNumberAndIndex", []interface{}{tag, fmt.Sprintf("0x%x", index)}, &out)
	return out, err
}

// GetTransactionByHash returns a transaction as a decoded JSON map, or nil if
// the hash is unknown (eth_getTransactionByHash).
func (c *Client) GetTransactionByHash(txHash string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := c.call("eth_getTransactionByHash", []interface{}{txHash}, &out)
	return out, err
}

// GetTransactionReceipt returns a receipt as a decoded JSON map, or nil if the
// transaction is not yet mined (eth_getTransactionReceipt).
func (c *Client) GetTransactionReceipt(txHash string) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := c.call("eth_getTransactionReceipt", []interface{}{txHash}, &out)
	return out, err
}

// GetStorageAt returns the 32-byte storage word at slot (eth_getStorageAt).
// An empty slot defaults to "0x0" and an empty block defaults to "latest".
func (c *Client) GetStorageAt(address, slot, block string) (string, error) {
	if slot == "" {
		slot = "0x0"
	}
	if block == "" {
		block = "latest"
	}
	var out string
	err := c.call("eth_getStorageAt", []interface{}{address, slot, block}, &out)
	return out, err
}

// EstimateGas estimates gas for a call object (eth_estimateGas).
func (c *Client) EstimateGas(tx map[string]interface{}) (uint64, error) {
	var hex string
	if err := c.call("eth_estimateGas", []interface{}{tx}, &hex); err != nil {
		return 0, err
	}
	n, err := hexBigInt(hex)
	if err != nil {
		return 0, err
	}
	return n.Uint64(), nil
}

// Call executes a read-only message call at the given block tag (eth_call).
// An empty block defaults to "latest".
func (c *Client) Call(tx map[string]interface{}, block string) (string, error) {
	if block == "" {
		block = "latest"
	}
	var out string
	err := c.call("eth_call", []interface{}{tx, block}, &out)
	return out, err
}

// SendRawTransaction broadcasts a signed transaction and returns its hash.
func (c *Client) SendRawTransaction(signedTxHex string) (string, error) {
	var out string
	err := c.call("eth_sendRawTransaction", []interface{}{signedTxHex}, &out)
	return out, err
}

// NetListening reports whether the node is listening for peers (net_listening).
func (c *Client) NetListening() (bool, error) {
	var out bool
	err := c.call("net_listening", nil, &out)
	return out, err
}

// TxPoolStatus is the result of txpool_status. Counts are kept as the
// 0x-prefixed hex strings returned by the node.
type TxPoolStatus struct {
	Pending string `json:"pending"`
	Queued  string `json:"queued"`
}

// TxPoolStatus returns pending and queued transaction counts (txpool_status).
func (c *Client) TxPoolStatus() (*TxPoolStatus, error) {
	var out TxPoolStatus
	if err := c.call("txpool_status", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WeiToEther converts a wei amount to a float number of IDN (ether).
func WeiToEther(wei *big.Int) *big.Float {
	f := new(big.Float).SetInt(wei)
	return new(big.Float).Quo(f, big.NewFloat(1e18))
}

// HasHexPrefix reports whether s begins with "0x" or "0X".
func HasHexPrefix(s string) bool {
	return len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X')
}

// StripHexPrefix returns s without a leading "0x" or "0X" prefix.
func StripHexPrefix(s string) string {
	return trim0x(s)
}

// EnsureHexPrefix returns s with a leading "0x" prefix.
func EnsureHexPrefix(s string) string {
	if HasHexPrefix(s) {
		return s
	}
	return "0x" + s
}

// HexByteLength returns the decoded byte length of an even-length hex string.
func HexByteLength(s string) (int, error) {
	body := trim0x(s)
	if len(body)%2 != 0 {
		return 0, fmt.Errorf("hex value must have even length")
	}
	for i := 0; i < len(body); i++ {
		c := body[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return 0, fmt.Errorf("invalid hex character")
		}
	}
	if len(body) == 0 {
		return 0, fmt.Errorf("empty hex value")
	}
	return len(body) / 2, nil
}

// IsAddress reports whether s is a 20-byte hex address, with or without a 0x prefix.
func IsAddress(s string) bool {
	body := trim0x(s)
	if len(body) != 40 {
		return false
	}
	for i := 0; i < len(body); i++ {
		c := body[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
