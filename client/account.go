// Package client provides an HTTP client that automatically handles x402
// payment flows for Stacks-based transactions.
package client

import (
	"github.com/x402-stacks/x402-stacks-go/v2/stackstx"
	"github.com/x402-stacks/x402-stacks-go/v2/types"
)

// StacksAccount holds the credentials and network configuration needed
// to sign x402 payment transactions.
type StacksAccount struct {
	Address    string
	PrivateKey string
	Network    string // CAIP-2 format (e.g., "stacks:2147483648")
	apiBaseURL string // override for testing (unexported)
}

// PrivateKeyToAccount derives a StacksAccount from a hex-encoded private key
// and a CAIP-2 network identifier (e.g., types.NetworkTestnet).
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
