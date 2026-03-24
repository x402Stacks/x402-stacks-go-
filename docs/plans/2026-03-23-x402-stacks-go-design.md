# x402-stacks-go Design Document

**Date:** 2026-03-23
**Status:** Approved
**Module:** `github.com/x402-stacks/x402-stacks-go`

## Overview

Standalone Go SDK for the x402 payment protocol on Stacks blockchain. Enables pay-per-use APIs via HTTP 402 with automatic cryptocurrency payments (STX, sBTC, USDCx). V2 protocol only. No dependency on the Coinbase x402 Go package.

## Project Structure

```
x402-stacks-go/
├── go.mod
├── types/
│   └── types.go                    # Shared V2 protocol types and constants
├── stackstx/
│   ├── keys.go                     # Private key → public key → Stacks address
│   ├── c32.go                      # Crockford base32 address encoding
│   ├── clarity.go                  # Clarity value serialization
│   ├── transaction.go              # Build STX transfers + SIP-010 contract calls
│   ├── authorization.go            # Spending conditions + ECDSA signing (SIP-005)
│   └── network.go                  # Stacks API interaction (nonce, fees)
├── facilitator/
│   └── client.go                   # HTTP client for facilitator service
├── client/
│   ├── account.go                  # PrivateKeyToAccount helper
│   ├── interceptor.go              # Core 402 interception + signing logic
│   └── http.go                     # *http.Client wrapper via RoundTripper
├── server/
│   ├── config.go                   # PaymentMiddlewareConfig
│   ├── middleware.go               # net/http middleware
│   └── gin.go                      # Gin middleware
└── examples/
    ├── client/main.go
    └── server/main.go
```

## Dependencies

- `github.com/decred/dcrd/dcrec/secp256k1/v4` — ECDSA signing (secp256k1)
- `github.com/gin-gonic/gin` — Gin middleware (optional)
- Standard library for everything else (`net/http`, `crypto/sha256`, `encoding/json`, etc.)

## Package: types

Shared V2 protocol structs used across client and server packages.

### Types

```go
// PaymentRequirements is returned by the server in a 402 response.
type PaymentRequirements struct {
    Scheme            string         `json:"scheme"`
    Network           string         `json:"network"`           // CAIP-2: "stacks:1", "stacks:2147483648"
    Amount            string         `json:"maxAmountRequired"`
    Asset             string         `json:"asset"`             // "STX", "SBTC", "USDCX" or contract ID
    PayTo             string         `json:"payTo"`
    MaxTimeoutSeconds int            `json:"maxTimeoutSeconds"`
    Resource          string         `json:"resource"`
    Description       string         `json:"description"`
    MimeType          string         `json:"mimeType"`
    OutputSchema      map[string]any `json:"outputSchema,omitempty"`
    Extra             map[string]any `json:"extra,omitempty"`
}

// PaymentPayload is sent by the client as payment proof.
type PaymentPayload struct {
    X402Version int            `json:"x402Version"`
    Scheme      string         `json:"scheme"`
    Network     string         `json:"network"`
    Payload     map[string]any `json:"payload"`   // contains "transaction" hex
    Resource    string         `json:"resource"`
}

// VerifyResponse from facilitator.
type VerifyResponse struct {
    IsValid       bool   `json:"isValid"`
    InvalidReason string `json:"invalidReason,omitempty"`
    Payer         string `json:"payer,omitempty"`
}

// SettleResponse from facilitator.
type SettleResponse struct {
    Success     bool   `json:"success"`
    ErrorReason string `json:"errorReason,omitempty"`
    Payer       string `json:"payer,omitempty"`
    Transaction string `json:"transaction,omitempty"`
    Network     string `json:"network,omitempty"`
}
```

### Constants

```go
// Networks (CAIP-2)
const (
    NetworkMainnet = "stacks:1"
    NetworkTestnet = "stacks:2147483648"
)

// Assets
const (
    AssetSTX   = "STX"
    AssetSBTC  = "SBTC"
    AssetUSDCX = "USDCX"
)

// HTTP headers
const (
    HeaderPaymentRequired  = "payment-required"
    HeaderPaymentSignature = "payment-signature"
    HeaderPaymentResponse  = "payment-response"
)

// Token contracts (SIP-010)
type TokenContract struct {
    Address  string
    Name     string
}
```

Default sBTC and USDCx contract addresses for mainnet and testnet are defined here.

## Package: stackstx

Transaction building and signing, ported from the Python SDK's `stacks_tx/` module. Scoped to only what's needed for STX transfers and SIP-010 contract calls.

### keys.go

```go
// PrivateKeyToPublicKey derives compressed secp256k1 public key.
func PrivateKeyToPublicKey(privKey []byte) ([]byte, error)

// PublicKeyToAddress derives a Stacks address from a public key.
// Applies hash160 (SHA-256 → RIPEMD-160) then c32check encoding.
// Network determines address version byte (mainnet=22/SP, testnet=26/ST).
func PublicKeyToAddress(pubKey []byte, network string) (string, error)

// hash160 applies SHA-256 then RIPEMD-160.
func hash160(data []byte) []byte
```

### c32.go

Crockford base32 encoding for Stacks addresses.

```go
// C32Encode encodes bytes to Crockford base32 string.
func C32Encode(data []byte) string

// C32CheckEncode encodes with version byte and checksum.
func C32CheckEncode(version byte, data []byte) string

// C32CheckDecode decodes a c32check-encoded string.
func C32CheckDecode(address string) (byte, []byte, error)
```

### clarity.go

Serializes Clarity values for SIP-010 contract call arguments. Only the types needed for `transfer(uint, principal, principal, optional buff)`.

```go
func SerializeUInt128(value *big.Int) []byte
func SerializePrincipal(address string) []byte
func SerializeBuff(data []byte) []byte
func SerializeOptionalNone() []byte
```

### transaction.go

High-level transaction builders.

```go
// BuildSTXTransfer builds a native STX token transfer transaction.
func BuildSTXTransfer(from, to string, amount uint64, nonce, fee uint64, network string) ([]byte, error)

// BuildContractCall builds a SIP-010 contract call transaction.
// Used for sBTC and USDCx transfers.
func BuildContractCall(from string, contract TokenContract, functionName string, args [][]byte, nonce, fee uint64, network string) ([]byte, error)
```

### authorization.go

Spending conditions and ECDSA signing per SIP-005.

```go
// CreateSpendingCondition creates a standard single-sig spending condition.
func CreateSpendingCondition(pubKey []byte, nonce, fee uint64) []byte

// SignTransaction signs a serialized transaction with the given private key.
// Computes sighash (SHA-512/256), presign hash, ECDSA sign, reorder to VRS.
func SignTransaction(txBytes []byte, privKey []byte) ([]byte, error)
```

### network.go

Stacks API interaction via Hiro endpoints.

```go
// APIEndpoint returns the Hiro API URL for the given CAIP-2 network.
func APIEndpoint(network string) string
// "stacks:1" → "https://api.mainnet.hiro.so"
// "stacks:2147483648" → "https://api.testnet.hiro.so"

// GetNonce fetches the current nonce for an address.
func GetNonce(ctx context.Context, address, apiURL string) (uint64, error)

// GetFeeEstimate fetches the current fee estimate.
func GetFeeEstimate(ctx context.Context, apiURL string) (uint64, error)
```

## Package: facilitator

HTTP client for communicating with the facilitator service.

```go
type Client struct {
    BaseURL    string
    HTTPClient *http.Client
}

func NewClient(facilitatorURL string) *Client

// Verify checks payment validity without settling.
func (c *Client) Verify(ctx context.Context, payload *types.PaymentPayload, requirements *types.PaymentRequirements) (*types.VerifyResponse, error)
// POST /verify

// Settle broadcasts and confirms the transaction.
func (c *Client) Settle(ctx context.Context, payload *types.PaymentPayload, requirements *types.PaymentRequirements) (*types.SettleResponse, error)
// POST /settle

// Supported returns supported payment schemes/networks.
func (c *Client) Supported(ctx context.Context) ([]string, error)
// GET /supported
```

Uses only `net/http` and `encoding/json`. No external dependencies.

## Package: client

Wraps `*http.Client` with automatic x402 payment handling via `http.RoundTripper`.

### account.go

```go
type StacksAccount struct {
    Address    string
    PrivateKey []byte
    Network    string // CAIP-2 network ID
}

// PrivateKeyToAccount derives a StacksAccount from a hex-encoded private key.
func PrivateKeyToAccount(privateKeyHex string, network string) (*StacksAccount, error)
```

### interceptor.go (internal)

Core logic for handling 402 responses:

```go
// signPayment builds and signs a Stacks transaction for the given payment requirements.
// 1. Determine tx type from asset (STX → transfer, sBTC/USDCx → contract call)
// 2. Fetch nonce and fee estimate from Stacks API
// 3. Build transaction via stackstx
// 4. Sign transaction
// 5. Encode as PaymentPayload, return base64 JSON
func signPayment(account *StacksAccount, req *types.PaymentRequirements) (string, error)

// decodePaymentRequirements decodes the base64 JSON payment-required header.
func decodePaymentRequirements(header string) ([]types.PaymentRequirements, error)
```

### http.go

```go
// PaymentTransport implements http.RoundTripper with automatic 402 handling.
type PaymentTransport struct {
    Base    http.RoundTripper
    Account *StacksAccount
}

func (t *PaymentTransport) RoundTrip(req *http.Request) (*http.Response, error)
// 1. Execute request with Base transport
// 2. If response is 402:
//    a. Decode payment-required header
//    b. Find first requirements matching our network
//    c. Sign payment
//    d. Retry request with payment-signature header
// 3. Return response

// NewPaymentClient creates an *http.Client with automatic payment handling.
func NewPaymentClient(account *StacksAccount) *http.Client

// NewPaymentClientFrom wraps an existing *http.Client with payment handling.
func NewPaymentClientFrom(base *http.Client, account *StacksAccount) *http.Client
```

## Package: server

HTTP middleware for protecting endpoints behind x402 payments.

### config.go

```go
type RouteConfig struct {
    Amount      string // in smallest unit (microSTX, satoshis, micro-USDCx)
    Asset       string // "STX", "SBTC", "USDCX"
    PayTo       string // recipient Stacks address
    Description string
    MimeType    string
    Scheme      string // defaults to "exact"
}

type Config struct {
    Network        string                    // CAIP-2 network ID
    FacilitatorURL string
    Routes         map[string]RouteConfig    // "GET /weather" → config
    Timeout        time.Duration             // defaults to 30s
}
```

### middleware.go (net/http)

```go
// PaymentMiddleware returns net/http middleware that enforces x402 payments.
func PaymentMiddleware(cfg Config) func(http.Handler) http.Handler

// GetPayment extracts the SettleResponse from the request context.
func GetPayment(r *http.Request) *types.SettleResponse
```

Middleware behavior:
1. Match `METHOD /path` against `cfg.Routes`
2. If not a protected route → pass through
3. If no `payment-signature` header → return 402 with `payment-required` header containing base64 JSON of PaymentRequirements
4. If header present → decode PaymentPayload, call facilitator Settle via `facilitator.Client`
5. If settlement succeeds → store SettleResponse in request context, call next handler
6. If settlement fails → return 402 with error

### gin.go

```go
// GinPaymentMiddleware returns Gin middleware that enforces x402 payments.
func GinPaymentMiddleware(cfg Config) gin.HandlerFunc

// GetGinPayment extracts the SettleResponse from Gin context.
func GetGinPayment(c *gin.Context) *types.SettleResponse
```

Same logic as `PaymentMiddleware`, adapted to Gin's `*gin.Context`.

## Examples

### examples/client/main.go

```go
package main

import (
    "encoding/json"
    "fmt"
    "os"

    "github.com/x402-stacks/x402-stacks-go/client"
)

func main() {
    account, err := client.PrivateKeyToAccount(os.Getenv("STACKS_PRIVATE_KEY"), "stacks:2147483648")
    if err != nil {
        panic(err)
    }

    httpClient := client.NewPaymentClient(account)

    resp, err := httpClient.Get("http://localhost:8080/weather")
    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()

    var data map[string]any
    json.NewDecoder(resp.Body).Decode(&data)
    fmt.Printf("Response: %+v\n", data)

    if h := resp.Header.Get("payment-response"); h != "" {
        fmt.Println("Payment settled successfully!")
    }
}
```

### examples/server/main.go

```go
package main

import (
    "net/http"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/x402-stacks/x402-stacks-go/server"
)

func main() {
    r := gin.Default()

    cfg := server.Config{
        Network:        "stacks:2147483648",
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
        c.JSON(http.StatusOK, gin.H{
            "weather":     "sunny",
            "temperature": 70,
        })
    })

    r.Run(":8080")
}
```

## Error Handling

All public functions return errors. The SDK uses standard Go error patterns:
- `stackstx` functions return errors for invalid keys, encoding failures, API failures
- `client.RoundTrip` returns errors for network failures but lets 402 errors through (handled internally)
- Server middleware returns HTTP 402 with structured error responses matching the V2 spec error codes

## Testing Strategy

Each package gets its own `_test.go` files:
- `stackstx/` — Unit tests with known test vectors from the Python SDK
- `facilitator/` — Tests with `httptest.Server` mocking the facilitator
- `client/` — Tests with `httptest.Server` returning 402 responses
- `server/` — Tests for both net/http and Gin middleware with mocked facilitator

## Supported Tokens

| Token | Type | Transaction |
|-------|------|------------|
| STX | Native | `token_transfer` payload |
| sBTC | SIP-010 | `contract_call` to sBTC contract `transfer` function |
| USDCx | SIP-010 | `contract_call` to USDCx contract `transfer` function |

Default contract addresses for mainnet and testnet are provided in `types/`.
