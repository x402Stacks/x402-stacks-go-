# x402-stacks-go

Go SDK for the [x402 payment protocol](https://www.x402.org/) on Stacks blockchain.

Turn any API into a pay-per-use service using HTTP 402. Clients pay automatically, servers gate endpoints with middleware — no Stripe, no subscriptions, just crypto micropayments.

## Installation

```bash
go get github.com/x402Stacks/x402-stacks-go/v2
```

## Quick Start: Client (Pays Automatically)

```go
package main

import (
    "encoding/json"
    "fmt"
    "os"

    "github.com/x402Stacks/x402-stacks-go/v2/client"
    "github.com/x402Stacks/x402-stacks-go/v2/types"
)

func main() {
    account, _ := client.PrivateKeyToAccount(
        os.Getenv("STACKS_PRIVATE_KEY"),
        types.NetworkTestnet,
    )

    httpClient := client.NewPaymentClient(account)

    resp, _ := httpClient.Get("https://api.example.com/premium-data")
    defer resp.Body.Close()

    var data map[string]any
    json.NewDecoder(resp.Body).Decode(&data)
    fmt.Println(data) // Payment happens automatically on 402
}
```

The client wraps `*http.Client` via a custom `http.RoundTripper`. When a server responds with 402, it signs a Stacks transaction and retries the request with the payment proof — completely transparent.

## Quick Start: Server (Requires Payment)

### Gin

```go
package main

import (
    "net/http"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/x402Stacks/x402-stacks-go/v2/server"
    "github.com/x402Stacks/x402-stacks-go/v2/types"
)

func main() {
    r := gin.Default()

    cfg := server.Config{
        Network:        types.NetworkTestnet,
        FacilitatorURL: "https://facilitator.stacksx402.com",
        Routes: map[string]server.RouteConfig{
            "GET /weather": {
                Amount:      "1000", // 0.001 STX in microSTX
                Asset:       "STX",
                PayTo:       os.Getenv("STACKS_ADDRESS"),
                Description: "Premium weather data",
                MimeType:    "application/json",
            },
        },
    }

    r.Use(server.GinPaymentMiddleware(cfg))

    r.GET("/weather", func(c *gin.Context) {
        payment := server.GetGinPayment(c)
        c.JSON(http.StatusOK, gin.H{
            "temperature": 72,
            "conditions":  "sunny",
            "paidBy":      payment.Payer,
        })
    })

    r.Run(":8080")
}
```

### net/http

```go
mux := http.NewServeMux()

mux.HandleFunc("/weather", func(w http.ResponseWriter, r *http.Request) {
    payment := server.GetPayment(r)
    json.NewEncoder(w).Encode(map[string]any{
        "temperature": 72,
        "paidBy":      payment.Payer,
    })
})

handler := server.PaymentMiddleware(cfg)(mux)
http.ListenAndServe(":8080", handler)
```

## How It Works

```
1. Client  ->  GET /api/data           ->  Server
2. Server  ->  402 + payment-required   ->  Client
3. Client signs STX transaction (not broadcast)
4. Client  ->  GET + payment-signature  ->  Server
5. Server  ->  Facilitator settles tx   ->  Blockchain
6. Server  ->  200 + data               ->  Client
```

The client never broadcasts directly — a facilitator service handles settlement.

## Packages

| Package | Import | Purpose |
|---------|--------|---------|
| **types** | `v2/types` | V2 protocol types, constants, helpers |
| **client** | `v2/client` | `*http.Client` wrapper with automatic payment |
| **server** | `v2/server` | net/http + Gin middleware |
| **facilitator** | `v2/facilitator` | Facilitator HTTP client (verify/settle) |
| **stackstx** | `v2/stackstx` | Stacks transaction building & signing |

## API Reference

### Client

```go
// Create account from hex private key
account, err := client.PrivateKeyToAccount("private-key-hex", types.NetworkTestnet)

// Create http.Client with automatic payment
httpClient := client.NewPaymentClient(account)

// Wrap an existing http.Client
httpClient := client.NewPaymentClientFrom(existingClient, account)
```

### Server

```go
// Configuration
cfg := server.Config{
    Network:        types.NetworkTestnet,
    FacilitatorURL: "https://facilitator.stacksx402.com",
    Routes: map[string]server.RouteConfig{
        "GET /path": {
            Amount: "1000",
            Asset:  "STX",
            PayTo:  "ST1...",
        },
    },
}

// net/http middleware
handler := server.PaymentMiddleware(cfg)(yourHandler)

// Gin middleware
r.Use(server.GinPaymentMiddleware(cfg))

// Access payment info
payment := server.GetPayment(r)         // net/http
payment := server.GetGinPayment(c)      // Gin
```

### Facilitator

```go
fc := facilitator.NewClient("https://facilitator.stacksx402.com")

verifyResp, _ := fc.Verify(payload, requirements)   // Check payment validity
settleResp, _ := fc.Settle(payload, requirements)    // Broadcast & confirm
supportedResp, _ := fc.Supported()                    // List supported schemes
```

### Types

```go
// Networks (CAIP-2)
types.NetworkMainnet  // "stacks:1"
types.NetworkTestnet  // "stacks:2147483648"

// Assets
types.AssetSTX   // "STX"
types.AssetSBTC  // "SBTC"
types.AssetUSDCX // "USDCX"

// Headers
types.HeaderPaymentRequired   // "payment-required"
types.HeaderPaymentSignature  // "payment-signature"
types.HeaderPaymentResponse   // "payment-response"

// Helpers
network, err := types.NetworkFromCAIP2("stacks:2147483648")  // "testnet"
caip2 := types.NetworkToCAIP2("testnet")                      // "stacks:2147483648"
info := types.AssetFromV2("STX")                              // AssetInfo{TokenType: "STX"}
contract := types.DefaultSBTCContract("testnet")              // TokenContract{...}
```

## Supported Tokens

| Token | Type | Usage |
|-------|------|-------|
| **STX** | Native | Default, no extra config |
| **sBTC** | SIP-010 | Set `Asset` to `"SBTC"` or contract address |
| **USDCx** | SIP-010 | Set `Asset` to `"USDCX"` or contract address |

## Environment Variables

```bash
# Client
STACKS_PRIVATE_KEY=your-private-key-hex

# Server
STACKS_ADDRESS=ST1...
FACILITATOR_URL=https://facilitator.stacksx402.com
NETWORK=testnet
```

Fund testnet wallets at: https://explorer.stacks.co/sandbox/faucet?chain=testnet

## Requirements

- Go >= 1.22
- Core: `github.com/decred/dcrd/dcrec/secp256k1/v4`, `golang.org/x/crypto`
- Gin middleware: `github.com/gin-gonic/gin` (optional)

## License

MIT
