package types

import (
	"encoding/json"
	"testing"
)

func TestPaymentRequirementsMarshal(t *testing.T) {
	pr := PaymentRequirements{
		Scheme:            "exact",
		Network:           NetworkTestnet,
		Amount:            "1000",
		Asset:             AssetSTX,
		PayTo:             "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
		MaxTimeoutSeconds: 300,
		Resource:          "https://example.com/weather",
		Description:       "Get weather data",
		MimeType:          "application/json",
	}
	data, err := json.Marshal(pr)
	if err != nil {
		t.Fatal(err)
	}

	var decoded map[string]interface{}
	json.Unmarshal(data, &decoded)

	if decoded["scheme"] != "exact" {
		t.Errorf("expected scheme=exact, got %v", decoded["scheme"])
	}
	if decoded["network"] != NetworkTestnet {
		t.Errorf("expected network=%s, got %v", NetworkTestnet, decoded["network"])
	}
	if decoded["maxAmountRequired"] != "1000" {
		t.Errorf("expected maxAmountRequired=1000, got %v", decoded["maxAmountRequired"])
	}
	if decoded["payTo"] != "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM" {
		t.Errorf("expected payTo address, got %v", decoded["payTo"])
	}
}

func TestPaymentRequirementsUnmarshal(t *testing.T) {
	raw := `{
		"scheme": "exact",
		"network": "stacks:2147483648",
		"maxAmountRequired": "1000",
		"asset": "STX",
		"payTo": "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
		"maxTimeoutSeconds": 300
	}`
	var pr PaymentRequirements
	if err := json.Unmarshal([]byte(raw), &pr); err != nil {
		t.Fatal(err)
	}
	if pr.Scheme != "exact" {
		t.Errorf("expected scheme=exact, got %s", pr.Scheme)
	}
	if pr.Amount != "1000" {
		t.Errorf("expected amount=1000, got %s", pr.Amount)
	}
	if pr.PayTo != "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM" {
		t.Errorf("expected payTo, got %s", pr.PayTo)
	}
}

func TestPaymentRequirementsRoundTrip(t *testing.T) {
	original := PaymentRequirements{
		Scheme:            "exact",
		Network:           NetworkTestnet,
		Amount:            "5000",
		Asset:             AssetSBTC,
		PayTo:             "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
		MaxTimeoutSeconds: 600,
		Resource:          "https://example.com/data",
		Description:       "Premium data",
		MimeType:          "application/json",
		OutputSchema:      map[string]any{"type": "object"},
		Extra:             map[string]any{"key": "value"},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded PaymentRequirements
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Scheme != original.Scheme {
		t.Errorf("Scheme mismatch: %s vs %s", decoded.Scheme, original.Scheme)
	}
	if decoded.Network != original.Network {
		t.Errorf("Network mismatch: %s vs %s", decoded.Network, original.Network)
	}
	if decoded.Amount != original.Amount {
		t.Errorf("Amount mismatch: %s vs %s", decoded.Amount, original.Amount)
	}
	if decoded.Asset != original.Asset {
		t.Errorf("Asset mismatch: %s vs %s", decoded.Asset, original.Asset)
	}
	if decoded.PayTo != original.PayTo {
		t.Errorf("PayTo mismatch: %s vs %s", decoded.PayTo, original.PayTo)
	}
	if decoded.MaxTimeoutSeconds != original.MaxTimeoutSeconds {
		t.Errorf("MaxTimeoutSeconds mismatch: %d vs %d", decoded.MaxTimeoutSeconds, original.MaxTimeoutSeconds)
	}
	if decoded.Resource != original.Resource {
		t.Errorf("Resource mismatch: %s vs %s", decoded.Resource, original.Resource)
	}
	if decoded.Description != original.Description {
		t.Errorf("Description mismatch: %s vs %s", decoded.Description, original.Description)
	}
	if decoded.MimeType != original.MimeType {
		t.Errorf("MimeType mismatch: %s vs %s", decoded.MimeType, original.MimeType)
	}
}

func TestPaymentPayloadMarshal(t *testing.T) {
	pp := PaymentPayload{
		X402Version: 2,
		Scheme:      "exact",
		Network:     NetworkTestnet,
		Payload: StacksPayload{
			Transaction: "abcdef0123456789",
		},
		Resource: "https://example.com/api",
		Accepted: PaymentRequirements{
			Scheme:            "exact",
			Network:           NetworkTestnet,
			Amount:            "1000",
			Asset:             AssetSTX,
			PayTo:             "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
			MaxTimeoutSeconds: 300,
		},
	}
	data, err := json.Marshal(pp)
	if err != nil {
		t.Fatal(err)
	}

	var decoded map[string]interface{}
	json.Unmarshal(data, &decoded)

	if decoded["x402Version"] != float64(2) {
		t.Errorf("expected x402Version=2, got %v", decoded["x402Version"])
	}
	payload := decoded["payload"].(map[string]interface{})
	if payload["transaction"] != "abcdef0123456789" {
		t.Errorf("expected transaction hex, got %v", payload["transaction"])
	}
}

func TestPaymentPayloadRoundTrip(t *testing.T) {
	original := PaymentPayload{
		X402Version: 2,
		Scheme:      "exact",
		Network:     NetworkMainnet,
		Payload:     StacksPayload{Transaction: "deadbeef"},
		Resource:    "https://api.example.com/v1",
		Accepted: PaymentRequirements{
			Scheme:  "exact",
			Network: NetworkMainnet,
			Amount:  "100",
			Asset:   AssetSTX,
			PayTo:   "SP1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRT",
		},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded PaymentPayload
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.X402Version != original.X402Version {
		t.Errorf("X402Version mismatch: %d vs %d", decoded.X402Version, original.X402Version)
	}
	if decoded.Payload.Transaction != original.Payload.Transaction {
		t.Errorf("Transaction mismatch: %s vs %s", decoded.Payload.Transaction, original.Payload.Transaction)
	}
	if decoded.Accepted.Amount != original.Accepted.Amount {
		t.Errorf("Accepted.Amount mismatch: %s vs %s", decoded.Accepted.Amount, original.Accepted.Amount)
	}
}

func TestVerifyResponseUnmarshal(t *testing.T) {
	raw := `{"isValid": true, "payer": "ST123"}`
	var vr VerifyResponse
	if err := json.Unmarshal([]byte(raw), &vr); err != nil {
		t.Fatal(err)
	}
	if !vr.IsValid {
		t.Error("expected isValid=true")
	}
	if vr.Payer != "ST123" {
		t.Errorf("expected payer=ST123, got %s", vr.Payer)
	}
}

func TestVerifyResponseRoundTrip(t *testing.T) {
	original := VerifyResponse{
		IsValid:       false,
		InvalidReason: "expired transaction",
		Payer:         "ST1ABC",
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded VerifyResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.IsValid != original.IsValid {
		t.Errorf("IsValid mismatch")
	}
	if decoded.InvalidReason != original.InvalidReason {
		t.Errorf("InvalidReason mismatch: %s vs %s", decoded.InvalidReason, original.InvalidReason)
	}
	if decoded.Payer != original.Payer {
		t.Errorf("Payer mismatch: %s vs %s", decoded.Payer, original.Payer)
	}
}

func TestVerifyResponseJSONFieldNames(t *testing.T) {
	vr := VerifyResponse{IsValid: true, InvalidReason: "test", Payer: "ST1"}
	data, err := json.Marshal(vr)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]interface{}
	json.Unmarshal(data, &m)
	if _, ok := m["isValid"]; !ok {
		t.Error("expected isValid JSON field")
	}
	if _, ok := m["invalidReason"]; !ok {
		t.Error("expected invalidReason JSON field")
	}
	if _, ok := m["payer"]; !ok {
		t.Error("expected payer JSON field")
	}
}

func TestSettleResponseUnmarshal(t *testing.T) {
	raw := `{"success": true, "payer": "ST123", "transaction": "0xabc", "network": "stacks:2147483648"}`
	var sr SettleResponse
	if err := json.Unmarshal([]byte(raw), &sr); err != nil {
		t.Fatal(err)
	}
	if !sr.Success {
		t.Error("expected success=true")
	}
	if sr.Transaction != "0xabc" {
		t.Errorf("expected transaction=0xabc, got %s", sr.Transaction)
	}
}

func TestSettleResponseRoundTrip(t *testing.T) {
	original := SettleResponse{
		Success:     true,
		ErrorReason: "",
		Payer:       "ST1XYZ",
		Transaction: "0xdeadbeef",
		Network:     NetworkTestnet,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded SettleResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Success != original.Success {
		t.Errorf("Success mismatch")
	}
	if decoded.Payer != original.Payer {
		t.Errorf("Payer mismatch: %s vs %s", decoded.Payer, original.Payer)
	}
	if decoded.Transaction != original.Transaction {
		t.Errorf("Transaction mismatch: %s vs %s", decoded.Transaction, original.Transaction)
	}
	if decoded.Network != original.Network {
		t.Errorf("Network mismatch: %s vs %s", decoded.Network, original.Network)
	}
}

func TestSettleResponseJSONFieldNames(t *testing.T) {
	sr := SettleResponse{Success: false, ErrorReason: "timeout", Payer: "ST1", Transaction: "0x1", Network: "stacks:1"}
	data, err := json.Marshal(sr)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]interface{}
	json.Unmarshal(data, &m)
	if _, ok := m["errorReason"]; !ok {
		t.Error("expected errorReason JSON field")
	}
}

func TestNetworkConstants(t *testing.T) {
	if NetworkMainnet != "stacks:1" {
		t.Errorf("expected stacks:1, got %s", NetworkMainnet)
	}
	if NetworkTestnet != "stacks:2147483648" {
		t.Errorf("expected stacks:2147483648, got %s", NetworkTestnet)
	}
}

func TestAssetConstants(t *testing.T) {
	if AssetSTX != "STX" {
		t.Errorf("expected STX, got %s", AssetSTX)
	}
	if AssetSBTC != "SBTC" {
		t.Errorf("expected SBTC, got %s", AssetSBTC)
	}
	if AssetUSDCX != "USDCX" {
		t.Errorf("expected USDCX, got %s", AssetUSDCX)
	}
}

func TestHeaderConstants(t *testing.T) {
	if HeaderPaymentRequired != "payment-required" {
		t.Errorf("expected payment-required, got %s", HeaderPaymentRequired)
	}
	if HeaderPaymentSignature != "payment-signature" {
		t.Errorf("expected payment-signature, got %s", HeaderPaymentSignature)
	}
	if HeaderPaymentResponse != "payment-response" {
		t.Errorf("expected payment-response, got %s", HeaderPaymentResponse)
	}
}

func TestNetworkFromCAIP2(t *testing.T) {
	tests := []struct {
		caip2   string
		want    string
		wantErr bool
	}{
		{"stacks:1", "mainnet", false},
		{"stacks:2147483648", "testnet", false},
		{"stacks:999", "", true},
		{"eip155:1", "", true},
	}
	for _, tt := range tests {
		got, err := NetworkFromCAIP2(tt.caip2)
		if tt.wantErr {
			if err == nil {
				t.Errorf("NetworkFromCAIP2(%q) expected error", tt.caip2)
			}
			continue
		}
		if err != nil {
			t.Errorf("NetworkFromCAIP2(%q) unexpected error: %v", tt.caip2, err)
			continue
		}
		if got != tt.want {
			t.Errorf("NetworkFromCAIP2(%q) = %q, want %q", tt.caip2, got, tt.want)
		}
	}
}

func TestNetworkToCAIP2(t *testing.T) {
	if NetworkToCAIP2("mainnet") != "stacks:1" {
		t.Error("mainnet -> stacks:1")
	}
	if NetworkToCAIP2("testnet") != "stacks:2147483648" {
		t.Error("testnet -> stacks:2147483648")
	}
}

func TestTokenContractDefaults(t *testing.T) {
	sbtc := DefaultSBTCContract("testnet")
	if sbtc.Address != "ST1F7QA2MDF17S807EPA36TSS8AMEFY4KA9TVGWXT" {
		t.Errorf("unexpected testnet sBTC address: %s", sbtc.Address)
	}
	if sbtc.Name != "sbtc-token" {
		t.Errorf("unexpected sBTC name: %s", sbtc.Name)
	}

	sbtcM := DefaultSBTCContract("mainnet")
	if sbtcM.Address != "SM3VDXK3WZZSA84XXFKAFAF15NNZX32CTSG82JFQ4" {
		t.Errorf("unexpected mainnet sBTC address: %s", sbtcM.Address)
	}

	usdcx := DefaultUSDCXContract("testnet")
	if usdcx.Address != "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM" {
		t.Errorf("unexpected testnet USDCx address: %s", usdcx.Address)
	}
	if usdcx.Name != "usdcx" {
		t.Errorf("unexpected USDCx name: %s", usdcx.Name)
	}

	usdcxM := DefaultUSDCXContract("mainnet")
	if usdcxM.Address != "SP120SBRBQJ00MCWS7TM5R8WJNTTKD5K0HFRC2CNE" {
		t.Errorf("unexpected mainnet USDCx address: %s", usdcxM.Address)
	}
}

func TestAssetFromV2(t *testing.T) {
	tests := []struct {
		asset     string
		wantToken string
		wantContract bool
	}{
		{"STX", "STX", false},
		{"SBTC", "sBTC", false},
		{"USDCX", "USDCx", false},
		{"ST1F7QA2MDF17S807EPA36TSS8AMEFY4KA9TVGWXT.sbtc-token", "sBTC", true},
		{"ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM.usdcx", "USDCx", true},
	}
	for _, tt := range tests {
		info := AssetFromV2(tt.asset)
		if info.TokenType != tt.wantToken {
			t.Errorf("AssetFromV2(%q).TokenType = %q, want %q", tt.asset, info.TokenType, tt.wantToken)
		}
		if tt.wantContract && info.TokenContract == nil {
			t.Errorf("AssetFromV2(%q) expected non-nil TokenContract", tt.asset)
		}
		if !tt.wantContract && info.TokenContract != nil {
			t.Errorf("AssetFromV2(%q) expected nil TokenContract, got %+v", tt.asset, info.TokenContract)
		}
	}
}

func TestPaymentRequiredMarshal(t *testing.T) {
	pr := PaymentRequired{
		X402Version: 2,
		Error:       "",
		Resource: ResourceInfo{
			URL:         "https://example.com/weather",
			Description: "Weather API",
			MimeType:    "application/json",
		},
		Accepts: []PaymentRequirements{
			{
				Scheme:  "exact",
				Network: NetworkTestnet,
				Amount:  "1000",
				Asset:   AssetSTX,
				PayTo:   "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
			},
		},
	}
	data, err := json.Marshal(pr)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]interface{}
	json.Unmarshal(data, &m)
	if m["x402Version"] != float64(2) {
		t.Errorf("expected x402Version=2, got %v", m["x402Version"])
	}
	accepts := m["accepts"].([]interface{})
	if len(accepts) != 1 {
		t.Errorf("expected 1 accept, got %d", len(accepts))
	}
}

func TestFacilitatorRequestMarshal(t *testing.T) {
	fr := FacilitatorRequest{
		X402Version: 2,
		PaymentPayload: PaymentPayload{
			X402Version: 2,
			Scheme:      "exact",
			Network:     NetworkTestnet,
			Payload:     StacksPayload{Transaction: "0xabc"},
			Resource:    "https://example.com/api",
		},
		PaymentRequirements: PaymentRequirements{
			Scheme:  "exact",
			Network: NetworkTestnet,
			Amount:  "1000",
			Asset:   AssetSTX,
			PayTo:   "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
		},
	}
	data, err := json.Marshal(fr)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]interface{}
	json.Unmarshal(data, &m)
	if m["x402Version"] != float64(2) {
		t.Errorf("expected x402Version=2, got %v", m["x402Version"])
	}
	if _, ok := m["paymentPayload"]; !ok {
		t.Error("expected paymentPayload JSON field")
	}
	if _, ok := m["paymentRequirements"]; !ok {
		t.Error("expected paymentRequirements JSON field")
	}
}
