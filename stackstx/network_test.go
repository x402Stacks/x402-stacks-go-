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
