# x402-stacks-go Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a standalone Go SDK for x402 payments on Stacks blockchain (V2 protocol, STX/sBTC/USDCx).

**Architecture:** Bottom-up build from crypto primitives → types → facilitator client → HTTP client wrapper → server middleware. Each package is independently testable. Transaction building is ported from the Python SDK's `stacks_tx/` module.

**Tech Stack:** Go 1.22+, `github.com/decred/dcrd/dcrec/secp256k1/v4` (ECDSA), `github.com/gin-gonic/gin` (optional middleware), standard library for everything else.

**Reference code:** Python SDK at `/Users/antoniosantiagoduenas/Documents/Development/stacks/x402-stacks-python/`

---

### Task 1: Project Setup

**Files:**
- Create: `go.mod`
- Create: directory structure

**Step 1: Initialize Go module and directories**

```bash
cd /Users/antoniosantiagoduenas/Documents/Development/stacks/x402-stacks-go
go mod init github.com/x402-stacks/x402-stacks-go
mkdir -p types stackstx facilitator client server examples/client examples/server
```

**Step 2: Add dependencies**

```bash
go get github.com/decred/dcrd/dcrec/secp256k1/v4
go get github.com/gin-gonic/gin
go get golang.org/x/crypto
```

Note: `golang.org/x/crypto` is needed for RIPEMD-160 (`golang.org/x/crypto/ripemd160`).

**Step 3: Commit**

```bash
git init
git add go.mod go.sum
git commit -m "feat: initialize x402-stacks-go module"
```

---

### Task 2: Types Package

**Files:**
- Create: `types/types.go`
- Test: `types/types_test.go`

**Step 1: Write the test**

```go
// types/types_test.go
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
		t.Error("mainnet → stacks:1")
	}
	if NetworkToCAIP2("testnet") != "stacks:2147483648" {
		t.Error("testnet → stacks:2147483648")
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
}

func TestAssetFromV2(t *testing.T) {
	tests := []struct {
		asset     string
		wantToken string
	}{
		{"STX", "STX"},
		{"SBTC", "sBTC"},
		{"USDCX", "USDCx"},
		{"ST1F7QA2MDF17S807EPA36TSS8AMEFY4KA9TVGWXT.sbtc-token", "sBTC"},
		{"ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM.usdcx", "USDCx"},
	}
	for _, tt := range tests {
		info := AssetFromV2(tt.asset)
		if info.TokenType != tt.wantToken {
			t.Errorf("AssetFromV2(%q).TokenType = %q, want %q", tt.asset, info.TokenType, tt.wantToken)
		}
	}
}
```

**Step 2: Run test to verify it fails**

Run: `cd /Users/antoniosantiagoduenas/Documents/Development/stacks/x402-stacks-go && go test ./types/ -v`
Expected: FAIL (types.go does not exist)

**Step 3: Write implementation**

```go
// types/types.go
package types

import (
	"fmt"
	"strings"
)

// CAIP-2 Network identifiers for Stacks.
const (
	NetworkMainnet = "stacks:1"
	NetworkTestnet = "stacks:2147483648"
)

// Asset identifiers.
const (
	AssetSTX   = "STX"
	AssetSBTC  = "SBTC"
	AssetUSDCX = "USDCX"
)

// HTTP header names (V2 protocol).
const (
	HeaderPaymentRequired  = "payment-required"
	HeaderPaymentSignature = "payment-signature"
	HeaderPaymentResponse  = "payment-response"
)

// TokenContract identifies a SIP-010 token contract.
type TokenContract struct {
	Address string `json:"address"`
	Name    string `json:"name"`
}

// DefaultSBTCContract returns the default sBTC contract for a network.
func DefaultSBTCContract(network string) TokenContract {
	if network == "mainnet" {
		return TokenContract{Address: "SM3VDXK3WZZSA84XXFKAFAF15NNZX32CTSG82JFQ4", Name: "sbtc-token"}
	}
	return TokenContract{Address: "ST1F7QA2MDF17S807EPA36TSS8AMEFY4KA9TVGWXT", Name: "sbtc-token"}
}

// DefaultUSDCXContract returns the default USDCx contract for a network.
func DefaultUSDCXContract(network string) TokenContract {
	if network == "mainnet" {
		return TokenContract{Address: "SP120SBRBQJ00MCWS7TM5R8WJNTTKD5K0HFRC2CNE", Name: "usdcx"}
	}
	return TokenContract{Address: "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM", Name: "usdcx"}
}

// ResourceInfo describes a protected resource.
type ResourceInfo struct {
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
}

// PaymentRequirements is returned by the server in a 402 response.
type PaymentRequirements struct {
	Scheme            string         `json:"scheme"`
	Network           string         `json:"network"`
	Amount            string         `json:"maxAmountRequired"`
	Asset             string         `json:"asset"`
	PayTo             string         `json:"payTo"`
	MaxTimeoutSeconds int            `json:"maxTimeoutSeconds"`
	Resource          string         `json:"resource,omitempty"`
	Description       string         `json:"description,omitempty"`
	MimeType          string         `json:"mimeType,omitempty"`
	OutputSchema      map[string]any `json:"outputSchema,omitempty"`
	Extra             map[string]any `json:"extra,omitempty"`
}

// PaymentRequired is the full 402 response body.
type PaymentRequired struct {
	X402Version int                   `json:"x402Version"`
	Error       string                `json:"error,omitempty"`
	Resource    ResourceInfo          `json:"resource"`
	Accepts     []PaymentRequirements `json:"accepts"`
}

// StacksPayload contains the signed transaction hex.
type StacksPayload struct {
	Transaction string `json:"transaction"`
}

// PaymentPayload is sent by the client as payment proof.
type PaymentPayload struct {
	X402Version int                 `json:"x402Version"`
	Scheme      string              `json:"scheme,omitempty"`
	Network     string              `json:"network,omitempty"`
	Payload     StacksPayload       `json:"payload"`
	Resource    string              `json:"resource,omitempty"`
	Accepted    PaymentRequirements `json:"accepted"`
}

// VerifyResponse from the facilitator.
type VerifyResponse struct {
	IsValid       bool   `json:"isValid"`
	InvalidReason string `json:"invalidReason,omitempty"`
	Payer         string `json:"payer,omitempty"`
}

// SettleResponse from the facilitator.
type SettleResponse struct {
	Success     bool   `json:"success"`
	ErrorReason string `json:"errorReason,omitempty"`
	Payer       string `json:"payer,omitempty"`
	Transaction string `json:"transaction,omitempty"`
	Network     string `json:"network,omitempty"`
}

// FacilitatorRequest is the request body for POST /verify and /settle.
type FacilitatorRequest struct {
	X402Version         int                 `json:"x402Version"`
	PaymentPayload      PaymentPayload      `json:"paymentPayload"`
	PaymentRequirements PaymentRequirements `json:"paymentRequirements"`
}

// NetworkFromCAIP2 converts a CAIP-2 identifier to "mainnet" or "testnet".
func NetworkFromCAIP2(caip2 string) (string, error) {
	switch caip2 {
	case NetworkMainnet:
		return "mainnet", nil
	case NetworkTestnet:
		return "testnet", nil
	default:
		if strings.HasPrefix(caip2, "stacks:") {
			return "", fmt.Errorf("unsupported Stacks network: %s", caip2)
		}
		return "", fmt.Errorf("invalid CAIP-2 format: %s", caip2)
	}
}

// NetworkToCAIP2 converts "mainnet"/"testnet" to CAIP-2 format.
func NetworkToCAIP2(network string) string {
	if network == "mainnet" {
		return NetworkMainnet
	}
	return NetworkTestnet
}

// AssetInfo holds parsed asset information.
type AssetInfo struct {
	TokenType     string
	TokenContract *TokenContract
}

// AssetFromV2 parses a V2 asset string into token type and optional contract.
func AssetFromV2(asset string) AssetInfo {
	switch asset {
	case "STX":
		return AssetInfo{TokenType: "STX"}
	case "SBTC":
		return AssetInfo{TokenType: "sBTC"}
	case "USDCX":
		return AssetInfo{TokenType: "USDCx"}
	}

	if strings.Contains(asset, ".") {
		parts := strings.SplitN(asset, ".", 2)
		address, name := parts[0], parts[1]
		lowerName := strings.ToLower(name)
		tc := &TokenContract{Address: address, Name: name}

		if strings.Contains(lowerName, "sbtc") || lowerName == "sbtc-token" {
			return AssetInfo{TokenType: "sBTC", TokenContract: tc}
		}
		if strings.Contains(lowerName, "usdc") || lowerName == "usdcx" {
			return AssetInfo{TokenType: "USDCx", TokenContract: tc}
		}
		return AssetInfo{TokenType: "STX", TokenContract: tc}
	}

	return AssetInfo{TokenType: "STX"}
}
```

**Step 4: Run tests**

Run: `cd /Users/antoniosantiagoduenas/Documents/Development/stacks/x402-stacks-go && go test ./types/ -v`
Expected: PASS

**Step 5: Commit**

```bash
git add types/
git commit -m "feat: add types package with V2 protocol structs and constants"
```

---

### Task 3: stackstx/c32 — Crockford Base32 Encoding

**Files:**
- Create: `stackstx/c32.go`
- Test: `stackstx/c32_test.go`

Ported from: `/Users/antoniosantiagoduenas/Documents/Development/stacks/x402-stacks-python/src/x402_stacks/stacks_tx/c32.py`

**Step 1: Write the test**

```go
// stackstx/c32_test.go
package stackstx

import (
	"bytes"
	"testing"
)

func TestC32EncodeDecodeRoundtripBasic(t *testing.T) {
	data, _ := hexDecode("deadbeef")
	encoded := C32Encode(data)
	decoded := C32Decode(encoded)
	if !bytes.Equal(decoded, data) {
		t.Errorf("roundtrip failed: got %x, want %x", decoded, data)
	}
}

func TestC32EncodeDecodeRoundtripZeros(t *testing.T) {
	data := []byte{0x00, 0x00, 0x01}
	encoded := C32Encode(data)
	decoded := C32Decode(encoded)
	if !bytes.Equal(decoded, data) {
		t.Errorf("roundtrip failed: got %x, want %x", decoded, data)
	}
}

func TestC32EncodeDecodeEmpty(t *testing.T) {
	if C32Encode(nil) != "" {
		t.Error("expected empty string for nil")
	}
	if C32Encode([]byte{}) != "" {
		t.Error("expected empty string for empty slice")
	}
	if len(C32Decode("")) != 0 {
		t.Error("expected empty slice for empty string")
	}
}

func TestC32EncodeDecodeSingleByte(t *testing.T) {
	for i := 0; i < 256; i++ {
		data := []byte{byte(i)}
		encoded := C32Encode(data)
		decoded := C32Decode(encoded)
		if !bytes.Equal(decoded, data) {
			t.Errorf("roundtrip failed for byte %d: got %x", i, decoded)
		}
	}
}

func TestC32CheckRoundtrip(t *testing.T) {
	data := make([]byte, 20)
	version := byte(22)
	encoded := C32CheckEncode(version, data)
	decVer, decData, err := C32CheckDecode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if decVer != version {
		t.Errorf("version: got %d, want %d", decVer, version)
	}
	if !bytes.Equal(decData, data) {
		t.Errorf("data mismatch")
	}
}

func TestC32CheckInvalidChecksum(t *testing.T) {
	data := make([]byte, 20)
	encoded := C32CheckEncode(22, data)
	// Corrupt last character
	lastChar := encoded[len(encoded)-1]
	replacement := byte('1')
	if lastChar == '1' {
		replacement = '2'
	}
	corrupted := encoded[:len(encoded)-1] + string(replacement)
	_, _, err := C32CheckDecode(corrupted)
	if err == nil {
		t.Error("expected checksum error")
	}
}

func TestC32CheckVersionRange(t *testing.T) {
	data := make([]byte, 20)
	for v := byte(0); v < 32; v++ {
		enc := C32CheckEncode(v, data)
		dv, dd, err := C32CheckDecode(enc)
		if err != nil {
			t.Errorf("version %d: %v", v, err)
			continue
		}
		if dv != v {
			t.Errorf("version: got %d, want %d", dv, v)
		}
		if !bytes.Equal(dd, data) {
			t.Error("data mismatch")
		}
	}
}

func TestC32CheckVersionOutOfRange(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for version 32")
		}
	}()
	C32CheckEncode(32, make([]byte, 20))
}

func TestC32AddressMainnet(t *testing.T) {
	h160, _ := hexDecode("0000000000000000000000000000000000000001")
	addr := C32Address(22, h160)
	if addr[:2] != "SP" {
		t.Errorf("expected SP prefix, got %s", addr[:2])
	}
}

func TestC32AddressTestnet(t *testing.T) {
	h160, _ := hexDecode("0000000000000000000000000000000000000001")
	addr := C32Address(26, h160)
	if addr[:2] != "ST" {
		t.Errorf("expected ST prefix, got %s", addr[:2])
	}
}

func TestC32AddressRoundtrip(t *testing.T) {
	h160, _ := hexDecode("abcdef0123456789abcdef0123456789abcdef01")
	for _, version := range []byte{22, 26} {
		addr := C32Address(version, h160)
		decVer, decHash, err := C32AddressDecode(addr)
		if err != nil {
			t.Fatal(err)
		}
		if decVer != version {
			t.Errorf("version: got %d, want %d", decVer, version)
		}
		if !bytes.Equal(decHash, h160) {
			t.Error("hash mismatch")
		}
	}
}

func TestC32AddressDecodeInvalidPrefix(t *testing.T) {
	_, _, err := C32AddressDecode("T123")
	if err == nil {
		t.Error("expected error for invalid prefix")
	}
}

func TestC32AddressInvalidHashLength(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for wrong hash length")
		}
	}()
	C32Address(22, make([]byte, 19))
}

// Helper
func hexDecode(s string) ([]byte, error) {
	b := make([]byte, len(s)/2)
	for i := 0; i < len(s); i += 2 {
		var val byte
		for j := 0; j < 2; j++ {
			c := s[i+j]
			switch {
			case c >= '0' && c <= '9':
				val = val*16 + (c - '0')
			case c >= 'a' && c <= 'f':
				val = val*16 + (c - 'a' + 10)
			case c >= 'A' && c <= 'F':
				val = val*16 + (c - 'A' + 10)
			}
		}
		b[i/2] = val
	}
	return b, nil
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./stackstx/ -v -run TestC32`
Expected: FAIL

**Step 3: Write implementation**

```go
// stackstx/c32.go
package stackstx

import (
	"crypto/sha256"
	"fmt"
	"math/big"
	"strings"
)

const c32Alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

var c32DecodeMap map[byte]int

func init() {
	c32DecodeMap = make(map[byte]int)
	for i, c := range c32Alphabet {
		c32DecodeMap[byte(c)] = i
		c32DecodeMap[byte(c+32)] = i // lowercase
	}
	// Handle ambiguous characters
	c32DecodeMap['O'] = 0
	c32DecodeMap['o'] = 0
	c32DecodeMap['L'] = 1
	c32DecodeMap['l'] = 1
	c32DecodeMap['I'] = 1
	c32DecodeMap['i'] = 1
}

// C32Encode encodes raw bytes into a c32 string (no checksum).
func C32Encode(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	num := new(big.Int).SetBytes(data)
	if num.Sign() == 0 {
		return strings.Repeat(string(c32Alphabet[0]), len(data))
	}

	var chars []byte
	mod := new(big.Int)
	base := big.NewInt(32)
	for num.Sign() > 0 {
		num.DivMod(num, base, mod)
		chars = append(chars, c32Alphabet[mod.Int64()])
	}

	// Reverse
	for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
		chars[i], chars[j] = chars[j], chars[i]
	}

	// Preserve leading zero bytes
	leadingZeros := 0
	for _, b := range data {
		if b == 0 {
			leadingZeros++
		} else {
			break
		}
	}

	return strings.Repeat(string(c32Alphabet[0]), leadingZeros) + string(chars)
}

// C32Decode decodes a c32 string back to raw bytes (no checksum).
func C32Decode(s string) []byte {
	if s == "" {
		return nil
	}

	// Normalize
	normalized := strings.ToUpper(s)
	normalized = strings.ReplaceAll(normalized, "O", "0")
	normalized = strings.ReplaceAll(normalized, "L", "1")
	normalized = strings.ReplaceAll(normalized, "I", "1")

	// Count leading zeros
	leadingZeros := 0
	for _, c := range normalized {
		if byte(c) == c32Alphabet[0] {
			leadingZeros++
		} else {
			break
		}
	}

	// Convert from base-32 to big.Int
	num := new(big.Int)
	base := big.NewInt(32)
	for _, c := range normalized {
		val, ok := c32DecodeMap[byte(c)]
		if !ok {
			return nil
		}
		num.Mul(num, base)
		num.Add(num, big.NewInt(int64(val)))
	}

	if num.Sign() == 0 {
		result := make([]byte, leadingZeros)
		return result
	}

	numBytes := num.Bytes()
	result := make([]byte, leadingZeros+len(numBytes))
	copy(result[leadingZeros:], numBytes)
	return result
}

func doubleSHA256(data []byte) []byte {
	first := sha256.Sum256(data)
	second := sha256.Sum256(first[:])
	return second[:]
}

// C32CheckEncode encodes data with version byte and checksum.
func C32CheckEncode(version byte, data []byte) string {
	if version >= 32 {
		panic(fmt.Sprintf("version must be 0-31, got %d", version))
	}

	checkData := append([]byte{version}, data...)
	checksum := doubleSHA256(checkData)[:4]

	payload := append(data, checksum...)
	c32Str := C32Encode(payload)

	return string(c32Alphabet[version]) + c32Str
}

// C32CheckDecode decodes a c32check-encoded string, returning (version, data, error).
func C32CheckDecode(s string) (byte, []byte, error) {
	if len(s) < 2 {
		return 0, nil, fmt.Errorf("c32check string too short")
	}

	// First character is version
	versionChar := strings.ToUpper(string(s[0]))
	versionChar = strings.ReplaceAll(versionChar, "O", "0")
	versionChar = strings.ReplaceAll(versionChar, "L", "1")
	versionChar = strings.ReplaceAll(versionChar, "I", "1")

	version, ok := c32DecodeMap[versionChar[0]]
	if !ok {
		return 0, nil, fmt.Errorf("invalid version character: %c", s[0])
	}

	payload := C32Decode(s[1:])
	if len(payload) < 4 {
		return 0, nil, fmt.Errorf("c32check data too short for checksum")
	}

	data := payload[:len(payload)-4]
	checksum := payload[len(payload)-4:]

	expectedChecksum := doubleSHA256(append([]byte{byte(version)}, data...))[:4]
	for i := 0; i < 4; i++ {
		if checksum[i] != expectedChecksum[i] {
			return 0, nil, fmt.Errorf("c32check checksum mismatch")
		}
	}

	return byte(version), data, nil
}

// C32Address creates a Stacks c32check address from version and hash160.
func C32Address(version byte, hash160 []byte) string {
	if len(hash160) != 20 {
		panic(fmt.Sprintf("hash160 must be 20 bytes, got %d", len(hash160)))
	}
	return "S" + C32CheckEncode(version, hash160)
}

// C32AddressDecode decodes a Stacks c32check address.
func C32AddressDecode(address string) (byte, []byte, error) {
	if len(address) == 0 || (address[0] != 'S' && address[0] != 's') {
		return 0, nil, fmt.Errorf("Stacks address must start with 'S'")
	}
	return C32CheckDecode(address[1:])
}
```

**Step 4: Run tests**

Run: `go test ./stackstx/ -v -run TestC32`
Expected: PASS

**Step 5: Commit**

```bash
git add stackstx/c32.go stackstx/c32_test.go
git commit -m "feat: add c32 encoding/decoding (Stacks address format)"
```

---

### Task 4: stackstx/keys — Key Derivation

**Files:**
- Create: `stackstx/keys.go`
- Test: `stackstx/keys_test.go`

Ported from: Python `stacks_tx/keys.py`

**Step 1: Write the test**

```go
// stackstx/keys_test.go
package stackstx

import (
	"encoding/hex"
	"testing"
)

const testPrivateKey = "edf9aee84d9b7abc145504dde6726c64f369d37ee34ced614f76c2dcb7004497"

func TestPublicKeyIs33Bytes(t *testing.T) {
	pub, err := PrivateKeyToPublicKey(testPrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	if len(pub) != 33 {
		t.Errorf("expected 33 bytes, got %d", len(pub))
	}
	if pub[0] != 0x02 && pub[0] != 0x03 {
		t.Errorf("expected compressed key prefix 02 or 03, got %02x", pub[0])
	}
}

func TestHash160Is20Bytes(t *testing.T) {
	pub, _ := PrivateKeyToPublicKey(testPrivateKey)
	h := Hash160(pub)
	if len(h) != 20 {
		t.Errorf("expected 20 bytes, got %d", len(h))
	}
}

func TestTestnetAddressPrefix(t *testing.T) {
	addr, err := PrivateKeyToAddress(testPrivateKey, "testnet")
	if err != nil {
		t.Fatal(err)
	}
	if addr[:2] != "ST" {
		t.Errorf("expected ST prefix, got %s", addr[:2])
	}
}

func TestMainnetAddressPrefix(t *testing.T) {
	addr, err := PrivateKeyToAddress(testPrivateKey, "mainnet")
	if err != nil {
		t.Fatal(err)
	}
	if addr[:2] != "SP" {
		t.Errorf("expected SP prefix, got %s", addr[:2])
	}
}

func TestDeterministic(t *testing.T) {
	addr1, _ := PrivateKeyToAddress(testPrivateKey, "testnet")
	addr2, _ := PrivateKeyToAddress(testPrivateKey, "testnet")
	if addr1 != addr2 {
		t.Error("addresses should be deterministic")
	}
}

func TestHexPrefixHandling(t *testing.T) {
	addr1, _ := PrivateKeyToAddress(testPrivateKey, "testnet")
	addr2, _ := PrivateKeyToAddress("0x"+testPrivateKey, "testnet")
	if addr1 != addr2 {
		t.Error("0x prefix should be handled")
	}
}

func TestCompressionFlagHandling(t *testing.T) {
	addr1, _ := PrivateKeyToAddress(testPrivateKey, "testnet")
	addr2, _ := PrivateKeyToAddress(testPrivateKey+"01", "testnet")
	if addr1 != addr2 {
		t.Error("01 compression suffix should be handled")
	}
}

func TestAddressVersion(t *testing.T) {
	if GetAddressVersion("mainnet") != 22 {
		t.Error("mainnet version should be 22")
	}
	if GetAddressVersion("testnet") != 26 {
		t.Error("testnet version should be 26")
	}
}

func TestPublicKeyToAddressRoundtrip(t *testing.T) {
	pub, _ := PrivateKeyToPublicKey(testPrivateKey)
	addr1, _ := PublicKeyToAddress(pub, "testnet")
	addr2, _ := PrivateKeyToAddress(testPrivateKey, "testnet")
	if addr1 != addr2 {
		t.Error("addresses should match")
	}
}

func TestPrivateKeyToPublicKeyDeterministic(t *testing.T) {
	pub1, _ := PrivateKeyToPublicKey(testPrivateKey)
	pub2, _ := PrivateKeyToPublicKey(testPrivateKey)
	if hex.EncodeToString(pub1) != hex.EncodeToString(pub2) {
		t.Error("public keys should be deterministic")
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./stackstx/ -v -run TestPublicKey`
Expected: FAIL

**Step 3: Write implementation**

```go
// stackstx/keys.go
package stackstx

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"golang.org/x/crypto/ripemd160"
)

const (
	AddressVersionMainnetSingleSig = 22
	AddressVersionTestnetSingleSig = 26
)

// cleanPrivateKeyHex normalizes a hex private key string.
func cleanPrivateKeyHex(keyHex string) string {
	keyHex = strings.TrimPrefix(keyHex, "0x")
	// Handle keys with compression flag suffix (01)
	if len(keyHex) == 66 && strings.HasSuffix(keyHex, "01") {
		keyHex = keyHex[:64]
	}
	return keyHex
}

// PrivateKeyToPublicKey derives a compressed secp256k1 public key (33 bytes).
func PrivateKeyToPublicKey(privateKeyHex string) ([]byte, error) {
	keyHex := cleanPrivateKeyHex(privateKeyHex)
	keyBytes, err := hex.DecodeString(keyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid hex key: %w", err)
	}
	privKey := secp256k1.PrivKeyFromBytes(keyBytes)
	pubKey := privKey.PubKey()
	return pubKey.SerializeCompressed(), nil
}

// Hash160 computes RIPEMD160(SHA256(data)).
func Hash160(data []byte) []byte {
	sha := sha256.Sum256(data)
	ripe := ripemd160.New()
	ripe.Write(sha[:])
	return ripe.Sum(nil)
}

// GetAddressVersion returns the address version byte for a network.
func GetAddressVersion(network string) byte {
	if network == "mainnet" {
		return AddressVersionMainnetSingleSig
	}
	return AddressVersionTestnetSingleSig
}

// PublicKeyToAddress derives a Stacks address from a compressed public key.
func PublicKeyToAddress(pubKey []byte, network string) (string, error) {
	h160 := Hash160(pubKey)
	version := GetAddressVersion(network)
	return C32Address(version, h160), nil
}

// PrivateKeyToAddress derives a Stacks address from a hex private key.
func PrivateKeyToAddress(privateKeyHex string, network string) (string, error) {
	pubKey, err := PrivateKeyToPublicKey(privateKeyHex)
	if err != nil {
		return "", err
	}
	return PublicKeyToAddress(pubKey, network)
}
```

**Step 4: Run tests**

Run: `go test ./stackstx/ -v -run "Test(PublicKey|Hash160|Testnet|Mainnet|Deterministic|Hex|Compression|AddressVersion)"`
Expected: PASS

**Step 5: Commit**

```bash
git add stackstx/keys.go stackstx/keys_test.go
git commit -m "feat: add key derivation (private key → public key → Stacks address)"
```

---

### Task 5: stackstx/clarity — Clarity Value Serialization

**Files:**
- Create: `stackstx/clarity.go`
- Test: `stackstx/clarity_test.go`

Ported from: Python `stacks_tx/clarity.py`

**Step 1: Write the test**

```go
// stackstx/clarity_test.go
package stackstx

import (
	"encoding/binary"
	"testing"
)

func TestSerializeUintZero(t *testing.T) {
	result := SerializeUint(0)
	if result[0] != ClarityTypeUint {
		t.Errorf("expected type %d, got %d", ClarityTypeUint, result[0])
	}
	if len(result) != 17 {
		t.Errorf("expected 17 bytes, got %d", len(result))
	}
	for i := 1; i < 17; i++ {
		if result[i] != 0 {
			t.Errorf("expected zero at position %d", i)
		}
	}
}

func TestSerializeUintOne(t *testing.T) {
	result := SerializeUint(1)
	if result[0] != ClarityTypeUint {
		t.Error("wrong type prefix")
	}
	if result[16] != 1 {
		t.Error("last byte should be 1")
	}
	for i := 1; i < 16; i++ {
		if result[i] != 0 {
			t.Errorf("expected zero at position %d", i)
		}
	}
}

func TestSerializeUintLargeValue(t *testing.T) {
	result := SerializeUint(1_000_000)
	if result[0] != ClarityTypeUint {
		t.Error("wrong type prefix")
	}
	// Read the 16-byte big-endian value
	// 1_000_000 fits in last 3 bytes: 0x0F4240
	val := uint64(0)
	for i := 9; i < 17; i++ {
		val = val<<8 | uint64(result[i])
	}
	if val != 1_000_000 {
		t.Errorf("expected 1000000, got %d", val)
	}
}

func TestSerializeStandardPrincipal(t *testing.T) {
	addr, _ := PrivateKeyToAddress(testPrivateKey, "testnet")
	result := SerializeStandardPrincipal(addr)
	if result[0] != ClarityTypeStandardPrincipal {
		t.Errorf("expected type %d, got %d", ClarityTypeStandardPrincipal, result[0])
	}
	if len(result) != 22 { // 1 type + 1 version + 20 hash
		t.Errorf("expected 22 bytes, got %d", len(result))
	}
}

func TestSerializeOptionalNone(t *testing.T) {
	result := SerializeOptionalNone()
	if len(result) != 1 || result[0] != ClarityTypeOptionalNone {
		t.Error("unexpected none serialization")
	}
}

func TestSerializeOptionalSome(t *testing.T) {
	inner := SerializeUint(42)
	result := SerializeOptionalSome(inner)
	if result[0] != ClarityTypeOptionalSome {
		t.Error("wrong type prefix")
	}
	if len(result) != 1+len(inner) {
		t.Errorf("expected %d bytes, got %d", 1+len(inner), len(result))
	}
	for i, b := range inner {
		if result[1+i] != b {
			t.Errorf("inner mismatch at %d", i)
		}
	}
}

func TestSerializeBufferEmpty(t *testing.T) {
	result := SerializeBuffer(nil)
	if result[0] != ClarityTypeBuffer {
		t.Error("wrong type prefix")
	}
	length := binary.BigEndian.Uint32(result[1:5])
	if length != 0 {
		t.Errorf("expected length 0, got %d", length)
	}
	if len(result) != 5 {
		t.Errorf("expected 5 bytes, got %d", len(result))
	}
}

func TestSerializeBufferData(t *testing.T) {
	data := []byte("hello")
	result := SerializeBuffer(data)
	if result[0] != ClarityTypeBuffer {
		t.Error("wrong type prefix")
	}
	length := binary.BigEndian.Uint32(result[1:5])
	if length != 5 {
		t.Errorf("expected length 5, got %d", length)
	}
	if string(result[5:]) != "hello" {
		t.Error("data mismatch")
	}
}

func TestSerializeBufferFromString(t *testing.T) {
	result := SerializeBufferFromString("hello")
	if result[0] != ClarityTypeBuffer {
		t.Error("wrong type prefix")
	}
	length := binary.BigEndian.Uint32(result[1:5])
	if length != 5 {
		t.Errorf("expected length 5, got %d", length)
	}
	if string(result[5:]) != "hello" {
		t.Error("data mismatch")
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./stackstx/ -v -run TestSerialize`
Expected: FAIL

**Step 3: Write implementation**

```go
// stackstx/clarity.go
package stackstx

import "encoding/binary"

// Clarity type IDs.
const (
	ClarityTypeUint              = 0x01
	ClarityTypeBuffer            = 0x02
	ClarityTypeStandardPrincipal = 0x05
	ClarityTypeContractPrincipal = 0x06
	ClarityTypeOptionalNone      = 0x09
	ClarityTypeOptionalSome      = 0x0A
)

// SerializeUint serializes a Clarity uint value.
// Format: type_id(1) + value(16 big-endian)
func SerializeUint(value uint64) []byte {
	result := make([]byte, 17)
	result[0] = ClarityTypeUint
	// Value in last 8 bytes of 16-byte big-endian field
	binary.BigEndian.PutUint64(result[9:], value)
	return result
}

// SerializeStandardPrincipal serializes a Clarity standard principal.
// Format: type_id(1) + version(1) + hash160(20)
func SerializeStandardPrincipal(address string) []byte {
	version, hash160, err := C32AddressDecode(address)
	if err != nil {
		panic("invalid address: " + err.Error())
	}
	result := make([]byte, 22)
	result[0] = ClarityTypeStandardPrincipal
	result[1] = version
	copy(result[2:], hash160)
	return result
}

// SerializeContractPrincipal serializes a Clarity contract principal.
// Format: type_id(1) + version(1) + hash160(20) + name_len(1) + name(n)
func SerializeContractPrincipal(address string, contractName string) []byte {
	version, hash160, err := C32AddressDecode(address)
	if err != nil {
		panic("invalid address: " + err.Error())
	}
	nameBytes := []byte(contractName)
	result := make([]byte, 23+len(nameBytes))
	result[0] = ClarityTypeContractPrincipal
	result[1] = version
	copy(result[2:22], hash160)
	result[22] = byte(len(nameBytes))
	copy(result[23:], nameBytes)
	return result
}

// SerializeOptionalNone serializes Clarity (none).
func SerializeOptionalNone() []byte {
	return []byte{ClarityTypeOptionalNone}
}

// SerializeOptionalSome serializes Clarity (some <inner>).
func SerializeOptionalSome(inner []byte) []byte {
	result := make([]byte, 1+len(inner))
	result[0] = ClarityTypeOptionalSome
	copy(result[1:], inner)
	return result
}

// SerializeBuffer serializes a Clarity buffer value.
// Format: type_id(1) + length(4 big-endian) + data
func SerializeBuffer(data []byte) []byte {
	result := make([]byte, 5+len(data))
	result[0] = ClarityTypeBuffer
	binary.BigEndian.PutUint32(result[1:5], uint32(len(data)))
	copy(result[5:], data)
	return result
}

// SerializeBufferFromString serializes a UTF-8 string as a Clarity buffer.
func SerializeBufferFromString(text string) []byte {
	return SerializeBuffer([]byte(text))
}
```

**Step 4: Run tests**

Run: `go test ./stackstx/ -v -run TestSerialize`
Expected: PASS

**Step 5: Commit**

```bash
git add stackstx/clarity.go stackstx/clarity_test.go
git commit -m "feat: add Clarity value serialization for SIP-010 calls"
```

---

### Task 6: stackstx/payloads — Payload Serialization

**Files:**
- Create: `stackstx/payloads.go`
- Test: (tested via transaction tests in Task 8)

Ported from: Python `stacks_tx/payloads.py`

**Step 1: Write implementation** (payloads are internal, tested through transaction builders)

```go
// stackstx/payloads.go
package stackstx

import "encoding/binary"

// SIP-005 payload types.
const (
	PayloadTypeTokenTransfer = 0x00
	PayloadTypeContractCall  = 0x02
)

// Principal type IDs for payload serialization.
const (
	PrincipalTypeStandard = 0x05
)

// MemoMaxLength is the maximum memo length in bytes.
const MemoMaxLength = 34

// serializeStandardPrincipalForPayload serializes a standard principal for payloads.
// Format: type_id(1) + version(1) + hash160(20)
func serializeStandardPrincipalForPayload(address string) []byte {
	version, hash160, err := C32AddressDecode(address)
	if err != nil {
		panic("invalid address: " + err.Error())
	}
	result := make([]byte, 22)
	result[0] = PrincipalTypeStandard
	result[1] = version
	copy(result[2:], hash160)
	return result
}

// SerializeTokenTransferPayload serializes a token transfer payload.
// Format: payload_type(1) + principal(22) + amount(8 BE) + memo(34 padded)
func SerializeTokenTransferPayload(recipient string, amount uint64, memo string) []byte {
	result := []byte{PayloadTypeTokenTransfer}
	result = append(result, serializeStandardPrincipalForPayload(recipient)...)

	amountBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(amountBytes, amount)
	result = append(result, amountBytes...)

	// Memo: 34 bytes, zero-padded
	memoBytes := []byte(memo)
	if len(memoBytes) > MemoMaxLength {
		memoBytes = memoBytes[:MemoMaxLength]
	}
	paddedMemo := make([]byte, MemoMaxLength)
	copy(paddedMemo, memoBytes)
	result = append(result, paddedMemo...)

	return result
}

// SerializeContractCallPayload serializes a contract call payload.
// Format: payload_type(1) + address(21) + contract_name_len(1) + contract_name
//
//	+ function_name_len(1) + function_name + num_args(4 BE) + args...
func SerializeContractCallPayload(contractAddress string, contractName string, functionName string, functionArgs [][]byte) []byte {
	result := []byte{PayloadTypeContractCall}

	// Contract address (version + hash160, no type prefix)
	version, hash160, err := C32AddressDecode(contractAddress)
	if err != nil {
		panic("invalid contract address: " + err.Error())
	}
	result = append(result, version)
	result = append(result, hash160...)

	// Contract name (length-prefixed)
	nameBytes := []byte(contractName)
	result = append(result, byte(len(nameBytes)))
	result = append(result, nameBytes...)

	// Function name (length-prefixed)
	fnBytes := []byte(functionName)
	result = append(result, byte(len(fnBytes)))
	result = append(result, fnBytes...)

	// Function arguments (4-byte count + concatenated args)
	argCount := make([]byte, 4)
	binary.BigEndian.PutUint32(argCount, uint32(len(functionArgs)))
	result = append(result, argCount...)
	for _, arg := range functionArgs {
		result = append(result, arg...)
	}

	return result
}
```

**Step 2: Commit**

```bash
git add stackstx/payloads.go
git commit -m "feat: add SIP-005 payload serialization (token transfer + contract call)"
```

---

### Task 7: stackstx/authorization — Signing

**Files:**
- Create: `stackstx/authorization.go`
- Test: (tested via transaction tests in Task 8)

Ported from: Python `stacks_tx/authorization.py`

**Step 1: Write implementation**

```go
// stackstx/authorization.go
package stackstx

import (
	"crypto/sha512"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
)

// SIP-005 constants.
const (
	AuthTypeStandard             = 0x04
	SingleSigSpendingCondition   = 0x00 // P2PKH
	SignatureLength              = 65
	TxVersionMainnet             = 0x00
	TxVersionTestnet             = 0x80
	ChainIDMainnet               = 0x00000001
	ChainIDTestnet               = 0x80000000
	AnchorModeAny                = 0x03
	PostConditionModeAllow       = 0x02
)

// sha512_256 computes SHA-512/256.
func sha512_256(data []byte) []byte {
	h := sha512.New512_256()
	h.Write(data)
	return h.Sum(nil)
}

// serializeSpendingCondition serializes a spending condition.
// Format: hash_mode(1) + signer(20) + nonce(8 BE) + fee(8 BE) + key_encoding(1) + signature(65)
func serializeSpendingCondition(hashMode byte, signer []byte, nonce, fee uint64, keyEncoding byte, signature []byte) []byte {
	result := make([]byte, 0, 103)
	result = append(result, hashMode)
	result = append(result, signer...) // 20 bytes

	nonceBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(nonceBytes, nonce)
	result = append(result, nonceBytes...)

	feeBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(feeBytes, fee)
	result = append(result, feeBytes...)

	result = append(result, keyEncoding)
	result = append(result, signature...) // 65 bytes
	return result
}

// serializeAuthorization serializes auth_type + spending condition.
func serializeAuthorization(authType byte, hashMode byte, signer []byte, nonce, fee uint64, keyEncoding byte, signature []byte) []byte {
	result := []byte{authType}
	result = append(result, serializeSpendingCondition(hashMode, signer, nonce, fee, keyEncoding, signature)...)
	return result
}

// serializeUnsignedTx serializes a full transaction with cleared auth.
func serializeUnsignedTx(version byte, chainID uint32, authType byte, hashMode byte, signer []byte, nonce, fee uint64, keyEncoding byte, signature []byte, anchorMode byte, postConditionMode byte, postConditions []byte, payload []byte) []byte {
	result := []byte{version}

	chainBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(chainBytes, chainID)
	result = append(result, chainBytes...)

	result = append(result, serializeAuthorization(authType, hashMode, signer, nonce, fee, keyEncoding, signature)...)
	result = append(result, anchorMode)
	result = append(result, postConditionMode)
	result = append(result, postConditions...)
	result = append(result, payload...)
	return result
}

// computePresignSighash computes the presign sighash for signing.
// Step 1: Serialize unsigned tx with cleared auth → SHA-512/256 → initial sighash
// Step 2: SHA-512/256(sighash + auth_type + actual_fee + actual_nonce) → presign sighash
func computePresignSighash(version byte, chainID uint32, authType byte, signer []byte, anchorMode byte, postConditionMode byte, postConditions []byte, payload []byte, actualFee, actualNonce uint64) []byte {
	// Step 1: initial sighash from cleared tx (nonce=0, fee=0, empty sig)
	clearedSig := make([]byte, SignatureLength)
	unsignedTx := serializeUnsignedTx(version, chainID, authType, SingleSigSpendingCondition, signer, 0, 0, 0x00, clearedSig, anchorMode, postConditionMode, postConditions, payload)
	initialSighash := sha512_256(unsignedTx)

	// Step 2: presign sighash with actual fee/nonce
	presignInput := make([]byte, 0, 32+1+8+8)
	presignInput = append(presignInput, initialSighash...)
	presignInput = append(presignInput, authType)

	feeBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(feeBytes, actualFee)
	presignInput = append(presignInput, feeBytes...)

	nonceBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(nonceBytes, actualNonce)
	presignInput = append(presignInput, nonceBytes...)

	return sha512_256(presignInput)
}

// signRecoverable signs a message hash with recoverable ECDSA, returning VRS (65 bytes).
// secp256k1 returns RSV. Stacks expects VRS.
func signRecoverable(privateKeyHex string, messageHash []byte) ([]byte, error) {
	keyHex := cleanPrivateKeyHex(privateKeyHex)
	keyBytes, err := hex.DecodeString(keyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid hex key: %w", err)
	}

	privKey := secp256k1.PrivKeyFromBytes(keyBytes)

	// Sign with recoverable signature
	sig := ecdsa.SignCompact(privKey, messageHash, false)
	// SignCompact returns [v, r(32), s(32)] — 65 bytes where v is recovery flag
	// v is at index 0, with 27 or 28 encoding
	// We need v as 0 or 1
	v := sig[0] - 27
	r := sig[1:33]
	s := sig[33:65]

	// Stacks expects VRS
	result := make([]byte, 65)
	result[0] = v
	copy(result[1:33], r)
	copy(result[33:65], s)
	return result, nil
}

// SignTransaction signs a transaction and returns the fully serialized signed tx bytes.
func SignTransaction(privateKeyHex string, version byte, chainID uint32, nonce, fee uint64, anchorMode byte, postConditionMode byte, postConditions []byte, payload []byte) ([]byte, error) {
	// Derive public key hash
	pubKey, err := PrivateKeyToPublicKey(privateKeyHex)
	if err != nil {
		return nil, err
	}
	pubKeyHash := Hash160(pubKey)

	// Compute presign sighash
	sighash := computePresignSighash(version, chainID, AuthTypeStandard, pubKeyHash, anchorMode, postConditionMode, postConditions, payload, fee, nonce)

	// Sign
	signature, err := signRecoverable(privateKeyHex, sighash)
	if err != nil {
		return nil, err
	}

	// Build final signed transaction
	result := serializeUnsignedTx(version, chainID, AuthTypeStandard, SingleSigSpendingCondition, pubKeyHash, nonce, fee, 0x00, signature, anchorMode, postConditionMode, postConditions, payload)
	return result, nil
}

// GetTxParams returns (version, chainID) for a network name.
func GetTxParams(network string) (byte, uint32) {
	network = strings.ToLower(network)
	if network == "mainnet" {
		return TxVersionMainnet, ChainIDMainnet
	}
	return TxVersionTestnet, ChainIDTestnet
}

// EmptyPostConditions returns serialized empty post-conditions (4-byte zero count).
func EmptyPostConditions() []byte {
	return make([]byte, 4)
}
```

**Step 2: Commit**

```bash
git add stackstx/authorization.go
git commit -m "feat: add SIP-005 authorization and ECDSA signing"
```

---

### Task 8: stackstx/transaction — High-Level Builders

**Files:**
- Create: `stackstx/transaction.go`
- Test: `stackstx/transaction_test.go`

Ported from: Python `stacks_tx/transaction.py`

**Step 1: Write the test**

```go
// stackstx/transaction_test.go
package stackstx

import (
	"encoding/hex"
	"testing"
)

func TestBuildSTXTransferReturnsHex(t *testing.T) {
	addr, _ := PrivateKeyToAddress(testPrivateKey, "testnet")
	txHex, err := BuildSTXTransfer(testPrivateKey, addr, 1000000, "", 0, 200, "testnet")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hex.DecodeString(txHex); err != nil {
		t.Errorf("not valid hex: %v", err)
	}
}

func TestBuildSTXTransferTestnetVersion(t *testing.T) {
	addr, _ := PrivateKeyToAddress(testPrivateKey, "testnet")
	txHex, err := BuildSTXTransfer(testPrivateKey, addr, 1000000, "", 0, 200, "testnet")
	if err != nil {
		t.Fatal(err)
	}
	if txHex[:2] != "80" {
		t.Errorf("expected testnet version 80, got %s", txHex[:2])
	}
}

func TestBuildSTXTransferMainnetVersion(t *testing.T) {
	addr, _ := PrivateKeyToAddress(testPrivateKey, "mainnet")
	txHex, err := BuildSTXTransfer(testPrivateKey, addr, 1000000, "", 0, 200, "mainnet")
	if err != nil {
		t.Fatal(err)
	}
	if txHex[:2] != "00" {
		t.Errorf("expected mainnet version 00, got %s", txHex[:2])
	}
}

func TestBuildSTXTransferWithMemo(t *testing.T) {
	addr, _ := PrivateKeyToAddress(testPrivateKey, "testnet")
	txHex, err := BuildSTXTransfer(testPrivateKey, addr, 1000000, "test", 0, 200, "testnet")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hex.DecodeString(txHex); err != nil {
		t.Errorf("not valid hex: %v", err)
	}
}

func TestBuildSTXTransferDeterministic(t *testing.T) {
	addr, _ := PrivateKeyToAddress(testPrivateKey, "testnet")
	tx1, _ := BuildSTXTransfer(testPrivateKey, addr, 1000000, "", 5, 300, "testnet")
	tx2, _ := BuildSTXTransfer(testPrivateKey, addr, 1000000, "", 5, 300, "testnet")
	if tx1 != tx2 {
		t.Error("transactions should be deterministic")
	}
}

func TestBuildContractCallReturnsHex(t *testing.T) {
	sender, _ := PrivateKeyToAddress(testPrivateKey, "testnet")
	fnArgs := [][]byte{
		SerializeUint(1000),
		SerializeStandardPrincipal(sender),
		SerializeStandardPrincipal(sender),
		SerializeOptionalNone(),
	}
	txHex, err := BuildContractCall(
		testPrivateKey,
		"ST1F7QA2MDF17S807EPA36TSS8AMEFY4KA9TVGWXT",
		"sbtc-token",
		"transfer",
		fnArgs,
		0, 200, "testnet",
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hex.DecodeString(txHex); err != nil {
		t.Errorf("not valid hex: %v", err)
	}
}

func TestBuildContractCallTestnetVersion(t *testing.T) {
	sender, _ := PrivateKeyToAddress(testPrivateKey, "testnet")
	fnArgs := [][]byte{
		SerializeUint(1000),
		SerializeStandardPrincipal(sender),
		SerializeStandardPrincipal(sender),
		SerializeOptionalNone(),
	}
	txHex, _ := BuildContractCall(
		testPrivateKey,
		"ST1F7QA2MDF17S807EPA36TSS8AMEFY4KA9TVGWXT",
		"sbtc-token",
		"transfer",
		fnArgs,
		0, 200, "testnet",
	)
	if txHex[:2] != "80" {
		t.Errorf("expected testnet version 80, got %s", txHex[:2])
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./stackstx/ -v -run TestBuild`
Expected: FAIL

**Step 3: Write implementation**

```go
// stackstx/transaction.go
package stackstx

import "encoding/hex"

// BuildSTXTransfer builds a signed STX token transfer transaction.
// Returns the hex-encoded signed transaction.
func BuildSTXTransfer(privateKey, recipient string, amount uint64, memo string, nonce, fee uint64, network string) (string, error) {
	version, chainID := GetTxParams(network)
	payload := SerializeTokenTransferPayload(recipient, amount, memo)
	postConditions := EmptyPostConditions()

	txBytes, err := SignTransaction(
		privateKey, version, chainID, nonce, fee,
		AnchorModeAny, PostConditionModeAllow, postConditions, payload,
	)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(txBytes), nil
}

// BuildContractCall builds a signed contract call transaction.
// Returns the hex-encoded signed transaction.
func BuildContractCall(privateKey, contractAddress, contractName, functionName string, functionArgs [][]byte, nonce, fee uint64, network string) (string, error) {
	version, chainID := GetTxParams(network)
	payload := SerializeContractCallPayload(contractAddress, contractName, functionName, functionArgs)
	postConditions := EmptyPostConditions()

	txBytes, err := SignTransaction(
		privateKey, version, chainID, nonce, fee,
		AnchorModeAny, PostConditionModeAllow, postConditions, payload,
	)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(txBytes), nil
}
```

**Step 4: Run tests**

Run: `go test ./stackstx/ -v`
Expected: ALL PASS

**Step 5: Commit**

```bash
git add stackstx/transaction.go stackstx/transaction_test.go
git commit -m "feat: add high-level transaction builders (STX transfer + contract call)"
```

---

### Task 9: stackstx/network — Stacks API Interaction

**Files:**
- Create: `stackstx/network.go`
- Test: `stackstx/network_test.go`

Ported from: Python `stacks_tx/network.py`

**Step 1: Write the test**

```go
// stackstx/network_test.go
package stackstx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPIEndpoint(t *testing.T) {
	if APIEndpoint("mainnet") != "https://api.hiro.so" {
		t.Errorf("unexpected mainnet URL: %s", APIEndpoint("mainnet"))
	}
	if APIEndpoint("testnet") != "https://api.testnet.hiro.so" {
		t.Errorf("unexpected testnet URL: %s", APIEndpoint("testnet"))
	}
}

func TestFetchAccountNonce(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"nonce": 42,
		})
	}))
	defer server.Close()

	nonce, err := FetchAccountNonce("ST123", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if nonce != 42 {
		t.Errorf("expected nonce 42, got %d", nonce)
	}
}

func TestFetchEstimatedFee(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("250"))
	}))
	defer server.Close()

	fee := FetchEstimatedFee(server.URL)
	if fee != 250 {
		t.Errorf("expected fee 250, got %d", fee)
	}
}

func TestFetchEstimatedFeeFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
	}))
	defer server.Close()

	fee := FetchEstimatedFee(server.URL)
	if fee != 200 {
		t.Errorf("expected fallback fee 200, got %d", fee)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./stackstx/ -v -run "TestAPI|TestFetch"`
Expected: FAIL

**Step 3: Write implementation**

```go
// stackstx/network.go
package stackstx

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

var apiURLs = map[string]string{
	"mainnet": "https://api.hiro.so",
	"testnet": "https://api.testnet.hiro.so",
}

// APIEndpoint returns the Hiro API base URL for the given network.
func APIEndpoint(network string) string {
	if url, ok := apiURLs[network]; ok {
		return url
	}
	return apiURLs["testnet"]
}

// FetchAccountNonce fetches the current nonce for an account.
// apiBaseURL can be a full base URL (for testing) or a network-derived URL.
func FetchAccountNonce(address, apiBaseURL string) (uint64, error) {
	url := fmt.Sprintf("%s/v2/accounts/%s?proof=0", apiBaseURL, address)
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var data struct {
		Nonce json.Number `json:"nonce"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, err
	}
	n, err := data.Nonce.Int64()
	if err != nil {
		return 0, err
	}
	return uint64(n), nil
}

// FetchEstimatedFee fetches an estimated fee. Falls back to 200 on error.
func FetchEstimatedFee(apiBaseURL string) uint64 {
	url := fmt.Sprintf("%s/v2/fees/transfer", apiBaseURL)
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 200
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return 200
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 200
	}

	fee, err := strconv.ParseUint(string(body), 10, 64)
	if err != nil {
		return 200
	}
	return fee
}
```

**Step 4: Run tests**

Run: `go test ./stackstx/ -v -run "TestAPI|TestFetch"`
Expected: PASS

**Step 5: Commit**

```bash
git add stackstx/network.go stackstx/network_test.go
git commit -m "feat: add Stacks API interaction (nonce, fee estimation)"
```

---

### Task 10: Facilitator Package

**Files:**
- Create: `facilitator/client.go`
- Test: `facilitator/client_test.go`

Ported from: Python `verifier_v2.py`

**Step 1: Write the test**

```go
// facilitator/client_test.go
package facilitator

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/x402-stacks/x402-stacks-go/types"
)

func TestVerify(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/verify" || r.Method != "POST" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"isValid": true,
			"payer":   "ST123",
		})
	}))
	defer server.Close()

	c := NewClient(server.URL)
	payload := &types.PaymentPayload{X402Version: 2}
	requirements := &types.PaymentRequirements{Scheme: "exact", Network: types.NetworkTestnet}

	resp, err := c.Verify(payload, requirements)
	if err != nil {
		t.Fatal(err)
	}
	if !resp.IsValid {
		t.Error("expected isValid=true")
	}
	if resp.Payer != "ST123" {
		t.Errorf("expected payer=ST123, got %s", resp.Payer)
	}
}

func TestSettle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/settle" || r.Method != "POST" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":     true,
			"payer":       "ST123",
			"transaction": "0xabc",
			"network":     types.NetworkTestnet,
		})
	}))
	defer server.Close()

	c := NewClient(server.URL)
	payload := &types.PaymentPayload{X402Version: 2}
	requirements := &types.PaymentRequirements{Scheme: "exact", Network: types.NetworkTestnet}

	resp, err := c.Settle(payload, requirements)
	if err != nil {
		t.Fatal(err)
	}
	if !resp.Success {
		t.Error("expected success=true")
	}
	if resp.Transaction != "0xabc" {
		t.Errorf("expected transaction=0xabc, got %s", resp.Transaction)
	}
}

func TestSettleHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"errorReason": "broadcast_failed",
		})
	}))
	defer server.Close()

	c := NewClient(server.URL)
	payload := &types.PaymentPayload{X402Version: 2}
	requirements := &types.PaymentRequirements{Scheme: "exact", Network: types.NetworkTestnet}

	resp, err := c.Settle(payload, requirements)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Success {
		t.Error("expected success=false")
	}
	if resp.ErrorReason != "broadcast_failed" {
		t.Errorf("expected errorReason=broadcast_failed, got %s", resp.ErrorReason)
	}
}

func TestSupported(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/supported" || r.Method != "GET" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"kinds": []map[string]interface{}{
				{"x402Version": 2, "scheme": "exact", "network": types.NetworkTestnet},
			},
			"extensions": []string{},
			"signers":    map[string][]string{},
		})
	}))
	defer server.Close()

	c := NewClient(server.URL)
	resp, err := c.Supported()
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Kinds) != 1 {
		t.Errorf("expected 1 kind, got %d", len(resp.Kinds))
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./facilitator/ -v`
Expected: FAIL

**Step 3: Write implementation**

```go
// facilitator/client.go
package facilitator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/x402-stacks/x402-stacks-go/types"
)

// SupportedKind describes a supported payment kind.
type SupportedKind struct {
	X402Version int            `json:"x402Version"`
	Scheme      string         `json:"scheme"`
	Network     string         `json:"network"`
	Extra       map[string]any `json:"extra,omitempty"`
}

// SupportedResponse is returned by GET /supported.
type SupportedResponse struct {
	Kinds      []SupportedKind        `json:"kinds"`
	Extensions []string               `json:"extensions"`
	Signers    map[string][]string    `json:"signers"`
}

// Client communicates with a facilitator service.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient creates a facilitator client.
func NewClient(facilitatorURL string) *Client {
	return &Client{
		BaseURL:    strings.TrimRight(facilitatorURL, "/"),
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) post(path string, body interface{}) ([]byte, int, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, 0, err
	}

	url := c.BaseURL + path
	req, err := http.NewRequest("POST", url, bytes.NewReader(data))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return respBody, resp.StatusCode, nil
}

// Verify checks payment validity without settling.
func (c *Client) Verify(payload *types.PaymentPayload, requirements *types.PaymentRequirements) (*types.VerifyResponse, error) {
	reqBody := types.FacilitatorRequest{
		X402Version:         2,
		PaymentPayload:      *payload,
		PaymentRequirements: *requirements,
	}

	respBody, statusCode, err := c.post("/verify", reqBody)
	if err != nil {
		return &types.VerifyResponse{
			IsValid:       false,
			InvalidReason: "unexpected_verify_error",
		}, nil
	}

	var result types.VerifyResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return &types.VerifyResponse{
			IsValid:       false,
			InvalidReason: "unexpected_verify_error",
		}, nil
	}

	if statusCode >= 400 && !result.IsValid {
		if result.InvalidReason == "" {
			result.InvalidReason = "unexpected_verify_error"
		}
	}

	return &result, nil
}

// Settle broadcasts and confirms the transaction.
func (c *Client) Settle(payload *types.PaymentPayload, requirements *types.PaymentRequirements) (*types.SettleResponse, error) {
	reqBody := types.FacilitatorRequest{
		X402Version:         2,
		PaymentPayload:      *payload,
		PaymentRequirements: *requirements,
	}

	respBody, statusCode, err := c.post("/settle", reqBody)
	if err != nil {
		return &types.SettleResponse{
			Success:     false,
			ErrorReason: "unexpected_settle_error",
			Network:     requirements.Network,
		}, nil
	}

	var result types.SettleResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return &types.SettleResponse{
			Success:     false,
			ErrorReason: "unexpected_settle_error",
			Network:     requirements.Network,
		}, nil
	}

	if statusCode >= 400 {
		result.Success = false
		if result.ErrorReason == "" {
			result.ErrorReason = fmt.Sprintf("http_error_%d", statusCode)
		}
		if result.Network == "" {
			result.Network = requirements.Network
		}
	}

	return &result, nil
}

// Supported returns supported payment schemes/networks.
func (c *Client) Supported() (*SupportedResponse, error) {
	url := c.BaseURL + "/supported"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return &SupportedResponse{}, nil
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return &SupportedResponse{}, nil
	}
	defer resp.Body.Close()

	var result SupportedResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return &SupportedResponse{}, nil
	}
	return &result, nil
}
```

**Step 4: Run tests**

Run: `go test ./facilitator/ -v`
Expected: PASS

**Step 5: Commit**

```bash
git add facilitator/
git commit -m "feat: add facilitator client (verify, settle, supported)"
```

---

### Task 11: Client Package — Account + Interceptor + HTTP Wrapper

**Files:**
- Create: `client/account.go`
- Create: `client/interceptor.go`
- Create: `client/http.go`
- Test: `client/client_test.go`

Ported from: Python `interceptor_v2.py` + `client_httpx.py`

**Step 1: Write the test**

```go
// client/client_test.go
package client

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/x402-stacks/x402-stacks-go/types"
)

const testKey = "edf9aee84d9b7abc145504dde6726c64f369d37ee34ced614f76c2dcb7004497"

func TestPrivateKeyToAccount(t *testing.T) {
	account, err := PrivateKeyToAccount(testKey, types.NetworkTestnet)
	if err != nil {
		t.Fatal(err)
	}
	if account.Address[:2] != "ST" {
		t.Errorf("expected ST prefix, got %s", account.Address[:2])
	}
	if account.Network != types.NetworkTestnet {
		t.Errorf("expected %s, got %s", types.NetworkTestnet, account.Network)
	}
}

func TestAutoPaymentOn402(t *testing.T) {
	callCount := 0
	// Mock nonce server
	nonceServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{"nonce": 0})
	}))
	defer nonceServer.Close()

	// Mock API server that returns 402 then 200
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if r.Header.Get(types.HeaderPaymentSignature) != "" {
			w.WriteHeader(200)
			json.NewEncoder(w).Encode(map[string]string{"data": "premium"})
			return
		}

		body := types.PaymentRequired{
			X402Version: 2,
			Resource:    types.ResourceInfo{URL: r.URL.String()},
			Accepts: []types.PaymentRequirements{{
				Scheme:            "exact",
				Network:           types.NetworkTestnet,
				Amount:            "1000",
				Asset:             "STX",
				PayTo:             "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
				MaxTimeoutSeconds: 300,
			}},
		}
		bodyBytes, _ := json.Marshal(body)
		headerVal := base64.StdEncoding.EncodeToString(bodyBytes)
		w.Header().Set(types.HeaderPaymentRequired, headerVal)
		w.WriteHeader(402)
		w.Write(bodyBytes)
	}))
	defer apiServer.Close()

	account, _ := PrivateKeyToAccount(testKey, types.NetworkTestnet)
	// Override API URL for testing
	account.apiBaseURL = nonceServer.URL

	httpClient := NewPaymentClient(account)
	resp, err := httpClient.Get(apiServer.URL + "/test")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	if callCount != 2 {
		t.Errorf("expected 2 calls (402 then 200), got %d", callCount)
	}
}

func TestNoRetryOn200(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		json.NewEncoder(w).Encode(map[string]string{"ok": "true"})
	}))
	defer server.Close()

	account, _ := PrivateKeyToAccount(testKey, types.NetworkTestnet)
	httpClient := NewPaymentClient(account)
	resp, err := httpClient.Get(server.URL + "/test")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	if callCount != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./client/ -v`
Expected: FAIL

**Step 3: Write account.go**

```go
// client/account.go
package client

import (
	"github.com/x402-stacks/x402-stacks-go/stackstx"
	"github.com/x402-stacks/x402-stacks-go/types"
)

// StacksAccount holds credentials for making x402 payments.
type StacksAccount struct {
	Address    string
	PrivateKey string
	Network    string // CAIP-2 format
	apiBaseURL string // override for testing
}

// PrivateKeyToAccount creates a StacksAccount from a hex private key.
// network should be a CAIP-2 identifier (e.g., types.NetworkTestnet).
func PrivateKeyToAccount(privateKeyHex string, network string) (*StacksAccount, error) {
	v1Network, err := types.NetworkFromCAIP2(network)
	if err != nil {
		return nil, err
	}
	address, err := stackstx.PrivateKeyToAddress(privateKeyHex, v1Network)
	if err != nil {
		return nil, err
	}
	return &StacksAccount{
		Address:    address,
		PrivateKey: privateKeyHex,
		Network:    network,
	}, nil
}
```

**Step 4: Write interceptor.go**

```go
// client/interceptor.go
package client

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/x402-stacks/x402-stacks-go/stackstx"
	"github.com/x402-stacks/x402-stacks-go/types"
)

// decodePaymentRequired decodes the base64 payment-required header.
func decodePaymentRequired(header string) (*types.PaymentRequired, error) {
	decoded, err := base64.StdEncoding.DecodeString(header)
	if err != nil {
		return nil, fmt.Errorf("invalid base64: %w", err)
	}
	var pr types.PaymentRequired
	if err := json.Unmarshal(decoded, &pr); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return &pr, nil
}

// selectPaymentOption finds the first Stacks-compatible payment option.
func selectPaymentOption(accepts []types.PaymentRequirements, account *StacksAccount) *types.PaymentRequirements {
	for i, opt := range accepts {
		if !strings.HasPrefix(opt.Network, "stacks:") {
			continue
		}
		if opt.Network == account.Network {
			return &accepts[i]
		}
	}
	return nil
}

// signPayment builds and signs a Stacks transaction for the given payment requirements.
func signPayment(account *StacksAccount, requirements *types.PaymentRequirements) (string, error) {
	v1Network, err := types.NetworkFromCAIP2(requirements.Network)
	if err != nil {
		return "", err
	}

	info := types.AssetFromV2(requirements.Asset)
	amount := parseAmount(requirements.Amount)
	memo := fmt.Sprintf("x402:%x", time.Now().Unix())
	if len(memo) > 34 {
		memo = memo[:34]
	}

	// Fetch nonce
	apiURL := account.apiBaseURL
	if apiURL == "" {
		apiURL = stackstx.APIEndpoint(v1Network)
	}
	nonce, err := stackstx.FetchAccountNonce(account.Address, apiURL)
	if err != nil {
		return "", fmt.Errorf("failed to fetch nonce: %w", err)
	}

	if info.TokenType == "sBTC" || info.TokenType == "USDCx" {
		tc := info.TokenContract
		if tc == nil {
			if info.TokenType == "sBTC" {
				contract := types.DefaultSBTCContract(v1Network)
				tc = &contract
			} else {
				contract := types.DefaultUSDCXContract(v1Network)
				tc = &contract
			}
		}

		fnArgs := [][]byte{
			stackstx.SerializeUint(amount),
			stackstx.SerializeStandardPrincipal(account.Address),
			stackstx.SerializeStandardPrincipal(requirements.PayTo),
			stackstx.SerializeOptionalSome(stackstx.SerializeBufferFromString(memo)),
		}

		return stackstx.BuildContractCall(
			account.PrivateKey,
			tc.Address, tc.Name, "transfer", fnArgs,
			nonce, 200, v1Network,
		)
	}

	return stackstx.BuildSTXTransfer(
		account.PrivateKey, requirements.PayTo, amount,
		memo, nonce, 200, v1Network,
	)
}

// encodePaymentPayload encodes a payment payload as base64 JSON.
func encodePaymentPayload(payload *types.PaymentPayload) (string, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

func parseAmount(s string) uint64 {
	var n uint64
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + uint64(c-'0')
		}
	}
	return n
}
```

**Step 5: Write http.go**

```go
// client/http.go
package client

import (
	"net/http"

	"github.com/x402-stacks/x402-stacks-go/types"
)

// PaymentTransport implements http.RoundTripper with automatic 402 handling.
type PaymentTransport struct {
	Base    http.RoundTripper
	Account *StacksAccount
}

// RoundTrip executes a request, handling 402 responses automatically.
func (t *PaymentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}

	resp, err := base.RoundTrip(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 402 {
		return resp, nil
	}

	// Decode payment requirements
	header := resp.Header.Get(types.HeaderPaymentRequired)
	if header == "" {
		return resp, nil
	}

	pr, err := decodePaymentRequired(header)
	if err != nil {
		return resp, nil
	}

	// Find compatible payment option
	requirements := selectPaymentOption(pr.Accepts, t.Account)
	if requirements == nil {
		return resp, nil
	}

	// Sign payment
	txHex, err := signPayment(t.Account, requirements)
	if err != nil {
		return resp, nil
	}

	// Build payment payload
	payload := &types.PaymentPayload{
		X402Version: 2,
		Scheme:      requirements.Scheme,
		Network:     requirements.Network,
		Payload:     types.StacksPayload{Transaction: txHex},
		Resource:    pr.Resource.URL,
		Accepted:    *requirements,
	}

	encoded, err := encodePaymentPayload(payload)
	if err != nil {
		return resp, nil
	}

	// Close the 402 response body
	resp.Body.Close()

	// Retry with payment header
	retryReq := req.Clone(req.Context())
	retryReq.Header.Set(types.HeaderPaymentSignature, encoded)

	return base.RoundTrip(retryReq)
}

// NewPaymentClient creates an *http.Client with automatic payment handling.
func NewPaymentClient(account *StacksAccount) *http.Client {
	return &http.Client{
		Transport: &PaymentTransport{
			Base:    http.DefaultTransport,
			Account: account,
		},
	}
}

// NewPaymentClientFrom wraps an existing *http.Client with payment handling.
func NewPaymentClientFrom(base *http.Client, account *StacksAccount) *http.Client {
	transport := base.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	return &http.Client{
		Transport: &PaymentTransport{
			Base:    transport,
			Account: account,
		},
		Timeout: base.Timeout,
	}
}
```

**Step 6: Run tests**

Run: `go test ./client/ -v`
Expected: PASS

**Step 7: Commit**

```bash
git add client/
git commit -m "feat: add client package with automatic 402 payment handling"
```

---

### Task 12: Server Package — Middleware

**Files:**
- Create: `server/config.go`
- Create: `server/middleware.go`
- Create: `server/gin.go`
- Test: `server/server_test.go`

Ported from: Python `middleware_fastapi.py` + `middleware_flask.py`

**Step 1: Write the test**

```go
// server/server_test.go
package server

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/x402-stacks/x402-stacks-go/types"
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
	cfg := testConfig("http://mock-facilitator:8085")
	handler := PaymentMiddleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"ok": "true"})
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != 402 {
		t.Errorf("expected 402, got %d", w.Code)
	}

	var body types.PaymentRequired
	json.NewDecoder(w.Body).Decode(&body)
	if body.X402Version != 2 {
		t.Errorf("expected x402Version=2, got %d", body.X402Version)
	}
	if len(body.Accepts) != 1 {
		t.Errorf("expected 1 accept, got %d", len(body.Accepts))
	}

	if w.Header().Get(types.HeaderPaymentRequired) == "" {
		t.Error("expected payment-required header")
	}
}

func TestPassesThroughUnprotectedRoutes(t *testing.T) {
	cfg := testConfig("http://mock-facilitator:8085")
	handler := PaymentMiddleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"ok": "true"})
	}))

	req := httptest.NewRequest("GET", "/other", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestReturns400InvalidPayload(t *testing.T) {
	cfg := testConfig("http://mock-facilitator:8085")
	handler := PaymentMiddleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set(types.HeaderPaymentSignature, "not-valid-base64!!!")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != 400 {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestSuccessfulPayment(t *testing.T) {
	// Mock facilitator
	facilitator := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":     true,
			"payer":       "ST123",
			"transaction": "0xabc",
			"network":     types.NetworkTestnet,
		})
	}))
	defer facilitator.Close()

	cfg := testConfig(facilitator.URL)
	handler := PaymentMiddleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payment := GetPayment(r)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":   true,
			"paid": payment != nil,
		})
	}))

	// Build valid payment payload
	payload := types.PaymentPayload{
		X402Version: 2,
		Accepted: types.PaymentRequirements{
			Scheme:  "exact",
			Network: types.NetworkTestnet,
			Amount:  "1000",
			Asset:   "STX",
			PayTo:   "ST1PQHQKV0RJXZFY1DGX8MNSNYVE3VGZJSRTPGZGM",
		},
		Payload: types.StacksPayload{Transaction: "abcdef"},
	}
	payloadBytes, _ := json.Marshal(payload)
	encoded := base64.StdEncoding.EncodeToString(payloadBytes)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set(types.HeaderPaymentSignature, encoded)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("expected 200, got %d", w.Code)
	}

	if w.Header().Get(types.HeaderPaymentResponse) == "" {
		t.Error("expected payment-response header")
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./server/ -v`
Expected: FAIL

**Step 3: Write config.go**

```go
// server/config.go
package server

import "time"

// RouteConfig defines payment requirements for a specific route.
type RouteConfig struct {
	Amount      string // in smallest unit (microSTX, sats, etc.)
	Asset       string // "STX", "SBTC", "USDCX"
	PayTo       string // recipient Stacks address
	Description string
	MimeType    string
	Scheme      string // defaults to "exact"
}

// Config configures the payment middleware.
type Config struct {
	Network        string                 // CAIP-2 network ID
	FacilitatorURL string
	Routes         map[string]RouteConfig // "GET /path" → config
	Timeout        time.Duration          // defaults to 30s
}
```

**Step 4: Write middleware.go**

```go
// server/middleware.go
package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/x402-stacks/x402-stacks-go/facilitator"
	"github.com/x402-stacks/x402-stacks-go/types"
)

type contextKey string

const paymentContextKey contextKey = "x402Payment"

// PaymentMiddleware returns net/http middleware that enforces x402 payments.
func PaymentMiddleware(cfg Config) func(http.Handler) http.Handler {
	fc := facilitator.NewClient(cfg.FacilitatorURL)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			routeKey := fmt.Sprintf("%s %s", r.Method, r.URL.Path)
			routeCfg, protected := cfg.Routes[routeKey]
			if !protected {
				next.ServeHTTP(w, r)
				return
			}

			sigHeader := r.Header.Get(types.HeaderPaymentSignature)
			if sigHeader == "" {
				sendPaymentRequired(w, r, cfg, routeCfg)
				return
			}

			// Decode payment payload
			decoded, err := base64.StdEncoding.DecodeString(sigHeader)
			if err != nil {
				writeJSON(w, 400, map[string]string{
					"error":   "invalid_payload",
					"message": "Invalid payment-signature header",
				})
				return
			}

			var payload types.PaymentPayload
			if err := json.Unmarshal(decoded, &payload); err != nil {
				writeJSON(w, 400, map[string]string{
					"error":   "invalid_payload",
					"message": "Invalid payment-signature JSON",
				})
				return
			}

			if payload.X402Version != 2 {
				writeJSON(w, 400, map[string]string{
					"error":   "invalid_x402_version",
					"message": "Only x402 v2 is supported",
				})
				return
			}

			// Build requirements
			scheme := routeCfg.Scheme
			if scheme == "" {
				scheme = "exact"
			}
			requirements := types.PaymentRequirements{
				Scheme:            scheme,
				Network:           cfg.Network,
				Amount:            routeCfg.Amount,
				Asset:             routeCfg.Asset,
				PayTo:             routeCfg.PayTo,
				MaxTimeoutSeconds: 300,
			}

			// Settle
			settlement, err := fc.Settle(&payload, &requirements)
			if err != nil || !settlement.Success {
				sendPaymentRequired(w, r, cfg, routeCfg)
				return
			}

			// Store payment in context
			ctx := context.WithValue(r.Context(), paymentContextKey, settlement)
			r = r.WithContext(ctx)

			// Wrap response writer to add payment-response header
			pw := &paymentResponseWriter{
				ResponseWriter: w,
				settlement:     settlement,
			}
			next.ServeHTTP(pw, r)
		})
	}
}

// GetPayment extracts the SettleResponse from the request context.
func GetPayment(r *http.Request) *types.SettleResponse {
	val := r.Context().Value(paymentContextKey)
	if val == nil {
		return nil
	}
	sr, _ := val.(*types.SettleResponse)
	return sr
}

func sendPaymentRequired(w http.ResponseWriter, r *http.Request, cfg Config, routeCfg RouteConfig) {
	scheme := routeCfg.Scheme
	if scheme == "" {
		scheme = "exact"
	}
	body := types.PaymentRequired{
		X402Version: 2,
		Resource: types.ResourceInfo{
			URL:         requestURL(r),
			Description: routeCfg.Description,
			MimeType:    routeCfg.MimeType,
		},
		Accepts: []types.PaymentRequirements{{
			Scheme:            scheme,
			Network:           cfg.Network,
			Amount:            routeCfg.Amount,
			Asset:             routeCfg.Asset,
			PayTo:             routeCfg.PayTo,
			MaxTimeoutSeconds: 300,
		}},
	}

	bodyBytes, _ := json.Marshal(body)
	headerVal := base64.StdEncoding.EncodeToString(bodyBytes)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set(types.HeaderPaymentRequired, headerVal)
	w.WriteHeader(402)
	w.Write(bodyBytes)
}

func requestURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s%s", scheme, r.Host, r.URL.String())
}

func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

type paymentResponseWriter struct {
	http.ResponseWriter
	settlement  *types.SettleResponse
	wroteHeader bool
}

func (pw *paymentResponseWriter) WriteHeader(code int) {
	if !pw.wroteHeader {
		payResp := map[string]interface{}{
			"success":     pw.settlement.Success,
			"payer":       pw.settlement.Payer,
			"transaction": pw.settlement.Transaction,
			"network":     pw.settlement.Network,
		}
		data, _ := json.Marshal(payResp)
		pw.ResponseWriter.Header().Set(types.HeaderPaymentResponse, base64.StdEncoding.EncodeToString(data))
		pw.wroteHeader = true
	}
	pw.ResponseWriter.WriteHeader(code)
}

func (pw *paymentResponseWriter) Write(b []byte) (int, error) {
	if !pw.wroteHeader {
		pw.WriteHeader(http.StatusOK)
	}
	return pw.ResponseWriter.Write(b)
}

// matchRoute checks if "METHOD /path" matches any configured route.
func matchRoute(routes map[string]RouteConfig, method, path string) (RouteConfig, bool) {
	key := fmt.Sprintf("%s %s", method, path)
	cfg, ok := routes[key]
	return cfg, ok
}
```

**Step 5: Write gin.go**

```go
// server/gin.go
package server

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/x402-stacks/x402-stacks-go/facilitator"
	"github.com/x402-stacks/x402-stacks-go/types"
)

const ginPaymentKey = "x402Payment"

// GinPaymentMiddleware returns Gin middleware that enforces x402 payments.
func GinPaymentMiddleware(cfg Config) gin.HandlerFunc {
	fc := facilitator.NewClient(cfg.FacilitatorURL)

	return func(c *gin.Context) {
		routeKey := fmt.Sprintf("%s %s", c.Request.Method, c.Request.URL.Path)
		routeCfg, protected := cfg.Routes[routeKey]
		if !protected {
			c.Next()
			return
		}

		sigHeader := c.GetHeader(types.HeaderPaymentSignature)
		if sigHeader == "" {
			ginSendPaymentRequired(c, cfg, routeCfg)
			c.Abort()
			return
		}

		// Decode payment payload
		decoded, err := base64.StdEncoding.DecodeString(sigHeader)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_payload",
				"message": "Invalid payment-signature header",
			})
			c.Abort()
			return
		}

		var payload types.PaymentPayload
		if err := json.Unmarshal(decoded, &payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_payload",
				"message": "Invalid payment-signature JSON",
			})
			c.Abort()
			return
		}

		if payload.X402Version != 2 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_x402_version",
				"message": "Only x402 v2 is supported",
			})
			c.Abort()
			return
		}

		scheme := routeCfg.Scheme
		if scheme == "" {
			scheme = "exact"
		}
		requirements := types.PaymentRequirements{
			Scheme:            scheme,
			Network:           cfg.Network,
			Amount:            routeCfg.Amount,
			Asset:             routeCfg.Asset,
			PayTo:             routeCfg.PayTo,
			MaxTimeoutSeconds: 300,
		}

		settlement, err := fc.Settle(&payload, &requirements)
		if err != nil || !settlement.Success {
			ginSendPaymentRequired(c, cfg, routeCfg)
			c.Abort()
			return
		}

		// Store payment
		c.Set(ginPaymentKey, settlement)

		// Add response header
		payResp := map[string]interface{}{
			"success":     settlement.Success,
			"payer":       settlement.Payer,
			"transaction": settlement.Transaction,
			"network":     settlement.Network,
		}
		data, _ := json.Marshal(payResp)
		c.Header(types.HeaderPaymentResponse, base64.StdEncoding.EncodeToString(data))

		c.Next()
	}
}

// GetGinPayment extracts the SettleResponse from Gin context.
func GetGinPayment(c *gin.Context) *types.SettleResponse {
	val, exists := c.Get(ginPaymentKey)
	if !exists {
		return nil
	}
	sr, _ := val.(*types.SettleResponse)
	return sr
}

func ginSendPaymentRequired(c *gin.Context, cfg Config, routeCfg RouteConfig) {
	scheme := routeCfg.Scheme
	if scheme == "" {
		scheme = "exact"
	}
	body := types.PaymentRequired{
		X402Version: 2,
		Resource: types.ResourceInfo{
			URL:         c.Request.URL.String(),
			Description: routeCfg.Description,
			MimeType:    routeCfg.MimeType,
		},
		Accepts: []types.PaymentRequirements{{
			Scheme:            scheme,
			Network:           cfg.Network,
			Amount:            routeCfg.Amount,
			Asset:             routeCfg.Asset,
			PayTo:             routeCfg.PayTo,
			MaxTimeoutSeconds: 300,
		}},
	}

	bodyBytes, _ := json.Marshal(body)
	headerVal := base64.StdEncoding.EncodeToString(bodyBytes)
	c.Header(types.HeaderPaymentRequired, headerVal)
	c.JSON(http.StatusPaymentRequired, body)
}
```

**Step 6: Run tests**

Run: `go test ./server/ -v`
Expected: PASS

**Step 7: Commit**

```bash
git add server/
git commit -m "feat: add server middleware (net/http + Gin) with x402 payment enforcement"
```

---

### Task 13: Examples

**Files:**
- Create: `examples/client/main.go`
- Create: `examples/server/main.go`

**Step 1: Write client example**

```go
// examples/client/main.go
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/x402-stacks/x402-stacks-go/client"
	"github.com/x402-stacks/x402-stacks-go/types"
)

func main() {
	account, err := client.PrivateKeyToAccount(
		os.Getenv("STACKS_PRIVATE_KEY"),
		types.NetworkTestnet,
	)
	if err != nil {
		fmt.Printf("Failed to create account: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Account address: %s\n", account.Address)

	httpClient := client.NewPaymentClient(account)

	resp, err := httpClient.Get("http://localhost:8080/weather")
	if err != nil {
		fmt.Printf("Request failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var data map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&data)
	fmt.Printf("Response: %+v\n", data)

	if h := resp.Header.Get(types.HeaderPaymentResponse); h != "" {
		fmt.Println("Payment settled successfully!")
	}
}
```

**Step 2: Write server example**

```go
// examples/server/main.go
package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/x402-stacks/x402-stacks-go/server"
	"github.com/x402-stacks/x402-stacks-go/types"
)

func main() {
	r := gin.Default()

	cfg := server.Config{
		Network:        types.NetworkTestnet,
		FacilitatorURL: "https://x402-facilitator.example.com",
		Routes: map[string]server.RouteConfig{
			"GET /weather": {
				Amount:      "1000",
				Asset:       "STX",
				PayTo:       os.Getenv("STACKS_ADDRESS"),
				Description: "Get weather data",
				MimeType:    "application/json",
			},
		},
	}

	r.Use(server.GinPaymentMiddleware(cfg))

	r.GET("/weather", func(c *gin.Context) {
		payment := server.GetGinPayment(c)
		c.JSON(http.StatusOK, gin.H{
			"weather":     "sunny",
			"temperature": 70,
			"paidBy":      payment.Payer,
		})
	})

	r.Run(":8080")
}
```

**Step 3: Commit**

```bash
git add examples/
git commit -m "feat: add client and server examples"
```

---

### Task 14: Build Verification and Cleanup

**Step 1: Run all tests**

```bash
cd /Users/antoniosantiagoduenas/Documents/Development/stacks/x402-stacks-go
go test ./... -v
```

Expected: ALL PASS

**Step 2: Run go vet**

```bash
go vet ./...
```

Expected: No issues

**Step 3: Tidy module**

```bash
go mod tidy
```

**Step 4: Final commit**

```bash
git add go.mod go.sum
git commit -m "chore: tidy module dependencies"
```

---

## Summary

| Task | Package | Description | Dependencies |
|------|---------|-------------|-------------|
| 1 | — | Project setup | — |
| 2 | types/ | V2 protocol types, constants, helpers | — |
| 3 | stackstx/ | c32 encoding/decoding | — |
| 4 | stackstx/ | Key derivation (secp256k1) | Task 3 |
| 5 | stackstx/ | Clarity value serialization | Task 3 |
| 6 | stackstx/ | Payload serialization (SIP-005) | Task 3 |
| 7 | stackstx/ | Authorization + ECDSA signing | Tasks 4, 6 |
| 8 | stackstx/ | High-level transaction builders | Task 7 |
| 9 | stackstx/ | Stacks API interaction | — |
| 10 | facilitator/ | Facilitator HTTP client | Task 2 |
| 11 | client/ | HTTP client with auto-payment | Tasks 2, 8, 9 |
| 12 | server/ | net/http + Gin middleware | Tasks 2, 10 |
| 13 | — | Client + server examples | Tasks 11, 12 |
| 14 | — | Build verification + cleanup | All |
