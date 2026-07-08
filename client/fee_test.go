package client

import (
	"encoding/binary"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/x402Stacks/x402-stacks-go/v2/stackstx"
	"github.com/x402Stacks/x402-stacks-go/v2/types"
)

func feeServer(t *testing.T, body string, status int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/fees/transfer" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

func TestEstimatePaymentFee_FloorWhenRateLow(t *testing.T) {
	// Mainnet reality (2026-07-08): rate "2" → 2*256 = 512, non-competitive.
	srv := feeServer(t, "2", http.StatusOK)
	defer srv.Close()

	if fee := estimatePaymentFee(srv.URL); fee != minPaymentFee {
		t.Fatalf("expected floor %d, got %d", minPaymentFee, fee)
	}
}

func TestEstimatePaymentFee_UsesEstimateWhenAboveFloor(t *testing.T) {
	srv := feeServer(t, "50", http.StatusOK) // 50*256 = 12800, between floor and cap
	defer srv.Close()

	if fee := estimatePaymentFee(srv.URL); fee != 50*estimatedTxSizeBytes {
		t.Fatalf("expected %d, got %d", 50*estimatedTxSizeBytes, fee)
	}
}

func TestEstimatePaymentFee_CapWhenRateAbsurd(t *testing.T) {
	srv := feeServer(t, "999999999", http.StatusOK)
	defer srv.Close()

	if fee := estimatePaymentFee(srv.URL); fee != maxPaymentFee {
		t.Fatalf("expected cap %d, got %d", maxPaymentFee, fee)
	}
}

func TestEstimatePaymentFee_FloorOnEndpointFailure(t *testing.T) {
	srv := feeServer(t, "", http.StatusInternalServerError)
	defer srv.Close()

	if fee := estimatePaymentFee(srv.URL); fee != minPaymentFee {
		t.Fatalf("expected floor %d on failure, got %d", minPaymentFee, fee)
	}
}

func TestEstimatePaymentFee_FloorOnOverflowRisk(t *testing.T) {
	// rate * size would overflow uint64: must clamp to cap, not wrap around.
	srv := feeServer(t, "18446744073709551615", http.StatusOK) // MaxUint64
	defer srv.Close()

	if fee := estimatePaymentFee(srv.URL); fee != maxPaymentFee {
		t.Fatalf("expected cap %d on overflow risk, got %d", maxPaymentFee, fee)
	}
}

func extractFeeFromTxHex(t *testing.T, txHex string) uint64 {
	t.Helper()
	raw, err := hex.DecodeString(txHex)
	if err != nil {
		t.Fatalf("decode tx hex: %v", err)
	}
	if len(raw) < 43 {
		t.Fatalf("tx too short: %d bytes", len(raw))
	}
	return binary.BigEndian.Uint64(raw[35:43])
}

func TestExtractFeeFromTxHex_KnownFee(t *testing.T) {
	// Ground truth: build a tx with an explicit fee and read it back.
	txHex, err := stackstx.BuildSTXTransfer(
		"edf9aee84d9b7abc145504dde6726c64f369d37ee34ced614f76c2dcb7004497",
		"ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM", 1, "memo", 0, 4242, "testnet")
	if err != nil {
		t.Fatalf("BuildSTXTransfer: %v", err)
	}
	if fee := extractFeeFromTxHex(t, txHex); fee != 4242 {
		t.Fatalf("offset wrong: expected 4242, got %d", fee)
	}
}

func TestSignPayment_SignsWithDynamicFee(t *testing.T) {
	// One fake API serving nonce, fee-rate, and (empty) chain-depth endpoints.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/extended/v1/address/"):
			_, _ = w.Write([]byte(`{"last_mempool_tx_nonce":null,"last_executed_tx_nonce":7}`))
		case strings.HasPrefix(r.URL.Path, "/v2/accounts/"):
			_, _ = w.Write([]byte(`{"nonce": 8}`))
		case r.URL.Path == "/v2/fees/transfer":
			_, _ = w.Write([]byte("50")) // → fee 50*256 = 12800
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	account, err := PrivateKeyToAccount(
		"edf9aee84d9b7abc145504dde6726c64f369d37ee34ced614f76c2dcb7004497",
		types.NetworkTestnet)
	if err != nil {
		t.Fatalf("PrivateKeyToAccount: %v", err)
	}
	account.apiBaseURL = srv.URL

	txHex, err := signPayment(account, &types.PaymentRequirements{
		Scheme:  "exact",
		Network: types.NetworkTestnet,
		Amount:  "10",
		Asset:   "STX",
		PayTo:   "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
	})
	if err != nil {
		t.Fatalf("signPayment: %v", err)
	}

	if fee := extractFeeFromTxHex(t, txHex); fee != 50*estimatedTxSizeBytes {
		t.Fatalf("expected dynamic fee %d in signed tx, got %d", 50*estimatedTxSizeBytes, fee)
	}
}

func TestSignPayment_RefusesWhenChainTooDeep(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/extended/v1/address/"):
			// 20 pending: exactly at the guard threshold.
			_, _ = w.Write([]byte(`{"last_mempool_tx_nonce":6638,"last_executed_tx_nonce":6618}`))
		case strings.HasPrefix(r.URL.Path, "/v2/accounts/"):
			_, _ = w.Write([]byte(`{"nonce": 6639}`))
		case r.URL.Path == "/v2/fees/transfer":
			_, _ = w.Write([]byte("2"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	account, err := PrivateKeyToAccount(
		"edf9aee84d9b7abc145504dde6726c64f369d37ee34ced614f76c2dcb7004497",
		types.NetworkTestnet)
	if err != nil {
		t.Fatalf("PrivateKeyToAccount: %v", err)
	}
	account.apiBaseURL = srv.URL

	_, err = signPayment(account, &types.PaymentRequirements{
		Scheme: "exact", Network: types.NetworkTestnet,
		Amount: "10", Asset: "STX",
		PayTo: "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
	})
	if err == nil {
		t.Fatal("expected refusal when chain depth >= 20, got nil error")
	}
	if !strings.Contains(err.Error(), "unconfirmed") {
		t.Fatalf("error should mention unconfirmed chain, got: %v", err)
	}
}

func TestSignPayment_AllowsWhenChainShallow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/extended/v1/address/"):
			// 19 pending: one below the threshold — must still sign.
			_, _ = w.Write([]byte(`{"last_mempool_tx_nonce":6637,"last_executed_tx_nonce":6618}`))
		case strings.HasPrefix(r.URL.Path, "/v2/accounts/"):
			_, _ = w.Write([]byte(`{"nonce": 6638}`))
		case r.URL.Path == "/v2/fees/transfer":
			_, _ = w.Write([]byte("2"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	account, err := PrivateKeyToAccount(
		"edf9aee84d9b7abc145504dde6726c64f369d37ee34ced614f76c2dcb7004497",
		types.NetworkTestnet)
	if err != nil {
		t.Fatalf("PrivateKeyToAccount: %v", err)
	}
	account.apiBaseURL = srv.URL

	if _, err := signPayment(account, &types.PaymentRequirements{
		Scheme: "exact", Network: types.NetworkTestnet,
		Amount: "10", Asset: "STX",
		PayTo: "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
	}); err != nil {
		t.Fatalf("expected signing to proceed at depth 19, got: %v", err)
	}
}
