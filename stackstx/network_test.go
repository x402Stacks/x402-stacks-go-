package stackstx

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPIEndpointMainnet(t *testing.T) {
	got := APIEndpoint("mainnet")
	want := "https://api.hiro.so"
	if got != want {
		t.Fatalf("APIEndpoint(\"mainnet\") = %q, want %q", got, want)
	}
}

func TestAPIEndpointTestnet(t *testing.T) {
	got := APIEndpoint("testnet")
	want := "https://api.testnet.hiro.so"
	if got != want {
		t.Fatalf("APIEndpoint(\"testnet\") = %q, want %q", got, want)
	}
}

func TestAPIEndpointUnknownDefaultsToTestnet(t *testing.T) {
	got := APIEndpoint("somethingelse")
	want := "https://api.testnet.hiro.so"
	if got != want {
		t.Fatalf("APIEndpoint(\"somethingelse\") = %q, want %q", got, want)
	}
}

func TestFetchAccountNonce(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/accounts/SP123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("proof") != "0" {
			t.Errorf("expected proof=0 query param, got %q", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"nonce": 42, "balance": "0x00"}`)
	}))
	defer srv.Close()

	nonce, err := FetchAccountNonce("SP123", srv.URL)
	if err != nil {
		t.Fatalf("FetchAccountNonce returned error: %v", err)
	}
	if nonce != 42 {
		t.Fatalf("FetchAccountNonce = %d, want 42", nonce)
	}
}

func TestFetchEstimatedFee(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/fees/transfer" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		fmt.Fprint(w, "250")
	}))
	defer srv.Close()

	fee := FetchEstimatedFee(srv.URL)
	if fee != 250 {
		t.Fatalf("FetchEstimatedFee = %d, want 250", fee)
	}
}

func TestFetchEstimatedFeeFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}))
	defer srv.Close()

	fee := FetchEstimatedFee(srv.URL)
	if fee != 200 {
		t.Fatalf("FetchEstimatedFee fallback = %d, want 200", fee)
	}
}

func TestFetchEstimatedFeeE_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/fees/transfer" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		_, _ = w.Write([]byte("2\n"))
	}))
	defer srv.Close()

	rate, err := FetchEstimatedFeeE(srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rate != 2 {
		t.Fatalf("expected rate 2, got %d", rate)
	}
}

func TestFetchEstimatedFeeE_ErrorOnBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	if _, err := FetchEstimatedFeeE(srv.URL); err == nil {
		t.Fatal("expected error on 500 response, got nil")
	}
}

func TestFetchEstimatedFeeE_ErrorOnGarbageBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"nonce": 0}`)) // what a wrong/mock endpoint returns
	}))
	defer srv.Close()

	if _, err := FetchEstimatedFeeE(srv.URL); err == nil {
		t.Fatal("expected parse error on JSON body, got nil")
	}
}

func TestPendingChainDepth_ComputesDepth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want := "/extended/v1/address/SPTEST/nonces"
		if r.URL.Path != want {
			t.Errorf("expected path %s, got %s", want, r.URL.Path)
		}
		// Real shape from api.mainnet.hiro.so during the 2026-07-08 incident.
		_, _ = w.Write([]byte(`{"last_mempool_tx_nonce":6638,"last_executed_tx_nonce":6611,"possible_next_nonce":6639,"detected_missing_nonces":[],"detected_mempool_nonces":[]}`))
	}))
	defer srv.Close()

	if depth := PendingChainDepth("SPTEST", srv.URL); depth != 27 {
		t.Fatalf("expected depth 27, got %d", depth)
	}
}

func TestPendingChainDepth_ZeroWhenNoMempoolTxs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Hiro returns null for last_mempool_tx_nonce when nothing is pending.
		_, _ = w.Write([]byte(`{"last_mempool_tx_nonce":null,"last_executed_tx_nonce":100,"possible_next_nonce":101}`))
	}))
	defer srv.Close()

	if depth := PendingChainDepth("SPTEST", srv.URL); depth != 0 {
		t.Fatalf("expected depth 0, got %d", depth)
	}
}

func TestPendingChainDepth_ZeroOnEndpointFailure(t *testing.T) {
	// Depth check is advisory: an unreachable/broken extended API must not
	// block payments, so all failures degrade to depth 0.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	if depth := PendingChainDepth("SPTEST", srv.URL); depth != 0 {
		t.Fatalf("expected depth 0 on failure, got %d", depth)
	}
}

func TestPendingChainDepth_ZeroOnGarbageBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"nonce": 0}`)) // shape of the client tests' catch-all mock
	}))
	defer srv.Close()

	if depth := PendingChainDepth("SPTEST", srv.URL); depth != 0 {
		t.Fatalf("expected depth 0 on unrelated JSON, got %d", depth)
	}
}
