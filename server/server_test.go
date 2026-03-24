package server

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/x402-stacks/x402-stacks-go/v2/types"
)

func testConfig(facilitatorURL string) Config {
	return Config{
		Network:        types.NetworkTestnet,
		FacilitatorURL: facilitatorURL,
		Routes: map[string]RouteConfig{
			"GET /test": {
				Amount:      "1000",
				Asset:       "STX",
				PayTo:       "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
				Description: "Test endpoint",
				MimeType:    "application/json",
			},
		},
	}
}

func TestReturns402WithoutPayment(t *testing.T) {
	cfg := testConfig("http://localhost:9999")

	handler := PaymentMiddleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusPaymentRequired {
		t.Fatalf("expected 402, got %d", rr.Code)
	}

	// Check body has x402Version=2 and accepts array with 1 entry
	body, err := io.ReadAll(rr.Body)
	if err != nil {
		t.Fatalf("failed to read body: %v", err)
	}
	var pr types.PaymentRequired
	if err := json.Unmarshal(body, &pr); err != nil {
		t.Fatalf("failed to unmarshal body: %v", err)
	}
	if pr.X402Version != 2 {
		t.Errorf("expected x402Version=2, got %d", pr.X402Version)
	}
	if len(pr.Accepts) != 1 {
		t.Fatalf("expected 1 accepts entry, got %d", len(pr.Accepts))
	}

	// Check payment-required header is set
	prHeader := rr.Header().Get(types.HeaderPaymentRequired)
	if prHeader == "" {
		t.Fatal("expected payment-required header to be set")
	}

	// Decode the header and verify it matches the body
	headerBytes, err := base64.StdEncoding.DecodeString(prHeader)
	if err != nil {
		t.Fatalf("failed to base64 decode payment-required header: %v", err)
	}
	var headerPR types.PaymentRequired
	if err := json.Unmarshal(headerBytes, &headerPR); err != nil {
		t.Fatalf("failed to unmarshal payment-required header: %v", err)
	}
	if headerPR.X402Version != 2 {
		t.Errorf("header x402Version expected 2, got %d", headerPR.X402Version)
	}
}

func TestPassesThroughUnprotectedRoutes(t *testing.T) {
	cfg := testConfig("http://localhost:9999")

	handler := PaymentMiddleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))

	req := httptest.NewRequest(http.MethodGet, "/other", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestReturns400InvalidPayload(t *testing.T) {
	cfg := testConfig("http://localhost:9999")

	handler := PaymentMiddleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(types.HeaderPaymentSignature, "not-valid-base64!!!")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}

	body, err := io.ReadAll(rr.Body)
	if err != nil {
		t.Fatalf("failed to read body: %v", err)
	}
	var errResp map[string]string
	if err := json.Unmarshal(body, &errResp); err != nil {
		t.Fatalf("failed to unmarshal error response: %v", err)
	}
	if errResp["error"] != "invalid_payload" {
		t.Errorf("expected error=invalid_payload, got %s", errResp["error"])
	}
}

func TestReturns400InvalidX402Version(t *testing.T) {
	cfg := testConfig("http://localhost:9999")

	handler := PaymentMiddleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Build a PaymentPayload with wrong version
	payload := types.PaymentPayload{
		X402Version: 1,
		Scheme:      "exact",
		Network:     types.NetworkTestnet,
		Payload:     types.StacksPayload{Transaction: "0xabc"},
	}
	payloadJSON, _ := json.Marshal(payload)
	payloadB64 := base64.StdEncoding.EncodeToString(payloadJSON)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(types.HeaderPaymentSignature, payloadB64)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}

	body, _ := io.ReadAll(rr.Body)
	var errResp map[string]string
	json.Unmarshal(body, &errResp)
	if errResp["error"] != "invalid_x402_version" {
		t.Errorf("expected error=invalid_x402_version, got %s", errResp["error"])
	}
}

func TestSuccessfulPayment(t *testing.T) {
	// Mock facilitator server
	facilitator := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/settle" {
			t.Errorf("expected /settle, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(types.SettleResponse{
			Success:     true,
			Payer:       "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
			Transaction: "0xdeadbeef",
			Network:     types.NetworkTestnet,
		})
	}))
	defer facilitator.Close()

	cfg := testConfig(facilitator.URL)

	var gotPayment *types.SettleResponse
	handler := PaymentMiddleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPayment = GetPayment(r)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	}))

	// Build a valid payment payload
	payload := types.PaymentPayload{
		X402Version: 2,
		Scheme:      "exact",
		Network:     types.NetworkTestnet,
		Payload:     types.StacksPayload{Transaction: "0xabc"},
		Accepted: types.PaymentRequirements{
			Scheme:  "exact",
			Network: types.NetworkTestnet,
			Amount:  "1000",
			Asset:   "STX",
			PayTo:   "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
		},
	}
	payloadJSON, _ := json.Marshal(payload)
	payloadB64 := base64.StdEncoding.EncodeToString(payloadJSON)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(types.HeaderPaymentSignature, payloadB64)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	// Check payment-response header is set
	prHeader := rr.Header().Get(types.HeaderPaymentResponse)
	if prHeader == "" {
		t.Fatal("expected payment-response header to be set")
	}

	// Decode and verify the response header
	headerBytes, err := base64.StdEncoding.DecodeString(prHeader)
	if err != nil {
		t.Fatalf("failed to decode payment-response header: %v", err)
	}
	var settleResp types.SettleResponse
	if err := json.Unmarshal(headerBytes, &settleResp); err != nil {
		t.Fatalf("failed to unmarshal payment-response header: %v", err)
	}
	if !settleResp.Success {
		t.Error("expected settle response Success=true")
	}
	if settleResp.Transaction != "0xdeadbeef" {
		t.Errorf("expected transaction=0xdeadbeef, got %s", settleResp.Transaction)
	}

	// Verify GetPayment returned the settle response in context
	if gotPayment == nil {
		t.Fatal("expected GetPayment to return non-nil")
	}
	if !gotPayment.Success {
		t.Error("expected GetPayment().Success=true")
	}
	if gotPayment.Payer != "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM" {
		t.Errorf("expected payer address, got %s", gotPayment.Payer)
	}
}
