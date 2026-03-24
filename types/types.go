// Package types defines the shared V2 protocol structs, constants, and helpers
// used across the x402-stacks-go SDK.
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
