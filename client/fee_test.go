package client

import (
	"net/http"
	"net/http/httptest"
	"testing"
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
