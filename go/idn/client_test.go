package idn

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newStubServer returns a test server that replies to any JSON-RPC request
// with the given raw result payload.
func newStubServer(t *testing.T, rawResult string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			t.Fatalf("read body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":`+rawResult+`}`)
	}))
}

func TestBlockNumber(t *testing.T) {
	srv := newStubServer(t, `"0x10"`)
	defer srv.Close()

	got, err := NewClient(srv.URL).BlockNumber()
	if err != nil {
		t.Fatal(err)
	}
	if got != 16 {
		t.Fatalf("want 16, got %d", got)
	}
}

func TestGetBalance(t *testing.T) {
	srv := newStubServer(t, `"0x29a2241af62c0000"`) // 3e18 wei
	defer srv.Close()

	bal, err := NewClient(srv.URL).GetBalance("0xabc")
	if err != nil {
		t.Fatal(err)
	}
	if bal.String() != "3000000000000000000" {
		t.Fatalf("want 3e18, got %s", bal.String())
	}
}

func TestRPCError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"jsonrpc":"2.0","id":1,"error":{"code":-32600,"message":"bad request"}}`)
	}))
	defer srv.Close()

	_, err := NewClient(srv.URL).BlockNumber()
	if err == nil || !strings.Contains(err.Error(), "bad request") {
		t.Fatalf("expected rpc error, got %v", err)
	}
}

func TestBlockTransactionCountAndListening(t *testing.T) {
	countSrv := newStubServer(t, `"0x3"`)
	defer countSrv.Close()
	got, err := NewClient(countSrv.URL).GetBlockTransactionCount("latest")
	if err != nil {
		t.Fatal(err)
	}
	if got != 3 {
		t.Fatalf("want 3, got %d", got)
	}

	listenSrv := newStubServer(t, `true`)
	defer listenSrv.Close()
	listening, err := NewClient(listenSrv.URL).NetListening()
	if err != nil {
		t.Fatal(err)
	}
	if !listening {
		t.Fatal("want listening")
	}
}

func TestProtocolVersionAndAccounts(t *testing.T) {
	protoSrv := newStubServer(t, `"0x41"`)
	defer protoSrv.Close()
	version, err := NewClient(protoSrv.URL).ProtocolVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != "0x41" {
		t.Fatalf("want 0x41, got %s", version)
	}

	acctSrv := newStubServer(t, `["0xabc"]`)
	defer acctSrv.Close()
	accounts, err := NewClient(acctSrv.URL).Accounts()
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 1 || accounts[0] != "0xabc" {
		t.Fatalf("unexpected accounts %#v", accounts)
	}
}

func TestHexPrefixHelpers(t *testing.T) {
	if !HasHexPrefix("0xab") || HasHexPrefix("ab") {
		t.Fatal("HasHexPrefix")
	}
	if StripHexPrefix("0Xab") != "ab" {
		t.Fatal("StripHexPrefix")
	}
	if EnsureHexPrefix("ab") != "0xab" || EnsureHexPrefix("0xab") != "0xab" {
		t.Fatal("EnsureHexPrefix")
	}
	n, err := HexByteLength("0xabcd")
	if err != nil || n != 2 {
		t.Fatalf("HexByteLength: %d %v", n, err)
	}
}
