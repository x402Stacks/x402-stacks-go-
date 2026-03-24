package client

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/x402-stacks/x402-stacks-go/v2/types"
)

func TestPrivateKeyToAccount(t *testing.T) {
	key := "edf9aee84d9b7abc145504dde6726c64f369d37ee34ced614f76c2dcb7004497"
	account, err := PrivateKeyToAccount(key, types.NetworkTestnet)
	if err != nil {
		t.Fatalf("PrivateKeyToAccount returned error: %v", err)
	}
	if !strings.HasPrefix(account.Address, "ST") {
		t.Errorf("expected testnet address starting with ST, got %s", account.Address)
	}
	if account.Network != types.NetworkTestnet {
		t.Errorf("expected network %s, got %s", types.NetworkTestnet, account.Network)
	}
	if account.PrivateKey != key {
		t.Errorf("expected private key preserved, got %s", account.PrivateKey)
	}
}

func TestAutoPaymentOn402(t *testing.T) {
	// Mock nonce server: returns {"nonce": 0} for any /v2/accounts/ request.
	nonceServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"nonce": 0}`))
	}))
	defer nonceServer.Close()

	// Build the payment-required header value.
	pr := types.PaymentRequired{
		X402Version: 2,
		Resource: types.ResourceInfo{
			URL:         "https://example.com/resource",
			Description: "test resource",
		},
		Accepts: []types.PaymentRequirements{
			{
				Scheme:            "exact",
				Network:           types.NetworkTestnet,
				Amount:            "1000",
				Asset:             "STX",
				PayTo:             "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
				MaxTimeoutSeconds: 300,
				Resource:          "https://example.com/resource",
			},
		},
	}
	prJSON, err := json.Marshal(pr)
	if err != nil {
		t.Fatalf("marshal PaymentRequired: %v", err)
	}
	prHeader := base64.StdEncoding.EncodeToString(prJSON)

	// Mock API server: returns 402 on first call (no payment-signature),
	// returns 200 on second call (has payment-signature).
	var callCount atomic.Int32
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount.Add(1)
		if r.Header.Get(types.HeaderPaymentSignature) == "" {
			// First call: return 402 with payment-required header.
			w.Header().Set(types.HeaderPaymentRequired, prHeader)
			w.WriteHeader(http.StatusPaymentRequired)
			_, _ = w.Write([]byte("payment required"))
			return
		}
		// Second call: has payment-signature, return 200.
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	}))
	defer apiServer.Close()

	key := "edf9aee84d9b7abc145504dde6726c64f369d37ee34ced614f76c2dcb7004497"
	account, err := PrivateKeyToAccount(key, types.NetworkTestnet)
	if err != nil {
		t.Fatalf("PrivateKeyToAccount: %v", err)
	}
	// Override API base URL to point to mock nonce server.
	account.apiBaseURL = nonceServer.URL

	client := NewPaymentClient(account)

	resp, err := client.Get(apiServer.URL + "/resource")
	if err != nil {
		t.Fatalf("client.Get returned error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
	if int(callCount.Load()) != 2 {
		t.Errorf("expected 2 calls, got %d", callCount.Load())
	}
}

func TestNoRetryOn200(t *testing.T) {
	var callCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount.Add(1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	}))
	defer server.Close()

	key := "edf9aee84d9b7abc145504dde6726c64f369d37ee34ced614f76c2dcb7004497"
	account, err := PrivateKeyToAccount(key, types.NetworkTestnet)
	if err != nil {
		t.Fatalf("PrivateKeyToAccount: %v", err)
	}

	client := NewPaymentClient(account)

	resp, err := client.Get(server.URL + "/resource")
	if err != nil {
		t.Fatalf("client.Get returned error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
	if int(callCount.Load()) != 1 {
		t.Errorf("expected 1 call, got %d", callCount.Load())
	}
}
