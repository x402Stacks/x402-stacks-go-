// Package server provides net/http and Gin middleware for protecting routes
// with x402 payments. It handles 402 negotiation, payment verification via
// a facilitator service, and settlement.
package server

import "time"

// RouteConfig describes the payment requirements for a single route.
type RouteConfig struct {
	Amount      string // in smallest unit (e.g. microSTX)
	Asset       string // "STX", "SBTC", "USDCX"
	PayTo       string // recipient Stacks address
	Description string
	MimeType    string
	Scheme      string // defaults to "exact"
}

// Config holds the server middleware configuration.
type Config struct {
	Network        string                 // CAIP-2 network ID (e.g. "stacks:2147483648")
	FacilitatorURL string                 // base URL of the facilitator service
	Routes         map[string]RouteConfig // "GET /path" -> config
	Timeout        time.Duration          // defaults to 30s
}
