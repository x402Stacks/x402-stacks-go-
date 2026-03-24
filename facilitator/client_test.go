package facilitator

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/x402-stacks/x402-stacks-go/v2/types"
)

func TestVerify(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/verify" {
			t.Errorf("expected /verify, got %s", r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}

		var req types.FacilitatorRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if req.X402Version != 2 {
			t.Errorf("expected X402Version=2, got %d", req.X402Version)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"isValid": true,
			"payer":   "ST123",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	payload := &types.PaymentPayload{
		X402Version: 2,
		Scheme:      "exact",
		Network:     types.NetworkTestnet,
		Payload:     types.StacksPayload{Transaction: "0xabc"},
	}
	requirements := &types.PaymentRequirements{
		Scheme:  "exact",
		Network: types.NetworkTestnet,
		Amount:  "1000",
		Asset:   "STX",
		PayTo:   "ST456",
	}

	resp, err := client.Verify(payload, requirements)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.IsValid {
		t.Error("expected IsValid=true")
	}
	if resp.Payer != "ST123" {
		t.Errorf("expected Payer=ST123, got %s", resp.Payer)
	}
}

func TestSettle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/settle" {
			t.Errorf("expected /settle, got %s", r.URL.Path)
		}

		var req types.FacilitatorRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if req.X402Version != 2 {
			t.Errorf("expected X402Version=2, got %d", req.X402Version)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"success":     true,
			"transaction": "0xdeadbeef",
			"network":     types.NetworkTestnet,
			"payer":       "ST123",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	payload := &types.PaymentPayload{
		X402Version: 2,
		Scheme:      "exact",
		Network:     types.NetworkTestnet,
		Payload:     types.StacksPayload{Transaction: "0xabc"},
	}
	requirements := &types.PaymentRequirements{
		Scheme:  "exact",
		Network: types.NetworkTestnet,
		Amount:  "1000",
		Asset:   "STX",
		PayTo:   "ST456",
	}

	resp, err := client.Settle(payload, requirements)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Success {
		t.Error("expected Success=true")
	}
	if resp.Transaction != "0xdeadbeef" {
		t.Errorf("expected Transaction=0xdeadbeef, got %s", resp.Transaction)
	}
	if resp.Network != types.NetworkTestnet {
		t.Errorf("expected Network=%s, got %s", types.NetworkTestnet, resp.Network)
	}
}

func TestSettleHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"success":     false,
			"errorReason": "broadcast_failed",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	payload := &types.PaymentPayload{
		X402Version: 2,
		Scheme:      "exact",
		Network:     types.NetworkTestnet,
		Payload:     types.StacksPayload{Transaction: "0xabc"},
	}
	requirements := &types.PaymentRequirements{
		Scheme:  "exact",
		Network: types.NetworkTestnet,
		Amount:  "1000",
		Asset:   "STX",
		PayTo:   "ST456",
	}

	resp, err := client.Settle(payload, requirements)
	if err != nil {
		t.Fatalf("unexpected error (should never return Go error): %v", err)
	}
	if resp.Success {
		t.Error("expected Success=false")
	}
	if resp.ErrorReason != "broadcast_failed" {
		t.Errorf("expected ErrorReason=broadcast_failed, got %s", resp.ErrorReason)
	}
}

func TestSupported(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/supported" {
			t.Errorf("expected /supported, got %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"kinds": []map[string]any{
				{
					"x402Version": 2,
					"scheme":      "exact",
					"network":     types.NetworkTestnet,
				},
				{
					"x402Version": 2,
					"scheme":      "exact",
					"network":     types.NetworkMainnet,
				},
			},
			"extensions": []string{"stx-transfer", "sip010-transfer"},
			"signers": map[string][]string{
				types.NetworkTestnet: {"ST123", "ST456"},
			},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	resp, err := client.Supported()
	if err != nil {
		t.Fatalf("unexpected error (should never return Go error): %v", err)
	}
	if len(resp.Kinds) != 2 {
		t.Fatalf("expected 2 kinds, got %d", len(resp.Kinds))
	}
	if resp.Kinds[0].X402Version != 2 {
		t.Errorf("expected X402Version=2, got %d", resp.Kinds[0].X402Version)
	}
	if resp.Kinds[0].Scheme != "exact" {
		t.Errorf("expected Scheme=exact, got %s", resp.Kinds[0].Scheme)
	}
	if resp.Kinds[0].Network != types.NetworkTestnet {
		t.Errorf("expected Network=%s, got %s", types.NetworkTestnet, resp.Kinds[0].Network)
	}
	if resp.Kinds[1].Network != types.NetworkMainnet {
		t.Errorf("expected Network=%s, got %s", types.NetworkMainnet, resp.Kinds[1].Network)
	}
	if len(resp.Extensions) != 2 {
		t.Fatalf("expected 2 extensions, got %d", len(resp.Extensions))
	}
	if resp.Extensions[0] != "stx-transfer" {
		t.Errorf("expected extension stx-transfer, got %s", resp.Extensions[0])
	}
	signers, ok := resp.Signers[types.NetworkTestnet]
	if !ok {
		t.Fatal("expected signers for testnet network")
	}
	if len(signers) != 2 {
		t.Fatalf("expected 2 signers, got %d", len(signers))
	}
	if signers[0] != "ST123" {
		t.Errorf("expected signer ST123, got %s", signers[0])
	}
}
