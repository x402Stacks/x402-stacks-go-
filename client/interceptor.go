package client

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/x402Stacks/x402-stacks-go/v2/stackstx"
	"github.com/x402Stacks/x402-stacks-go/v2/types"
)

// decodePaymentRequired decodes a base64-encoded payment-required header
// value into a PaymentRequired struct.
func decodePaymentRequired(header string) (*types.PaymentRequired, error) {
	data, err := base64.StdEncoding.DecodeString(header)
	if err != nil {
		return nil, fmt.Errorf("decode payment-required header: %w", err)
	}
	var pr types.PaymentRequired
	if err := json.Unmarshal(data, &pr); err != nil {
		return nil, fmt.Errorf("unmarshal payment-required: %w", err)
	}
	return &pr, nil
}

// selectPaymentOption finds the first payment option that matches a Stacks
// network compatible with the given account.
func selectPaymentOption(accepts []types.PaymentRequirements, account *StacksAccount) *types.PaymentRequirements {
	for i := range accepts {
		if strings.HasPrefix(accepts[i].Network, "stacks:") && accepts[i].Network == account.Network {
			return &accepts[i]
		}
	}
	return nil
}

// signPayment builds and signs a Stacks transaction that fulfills the given
// payment requirements using the provided account.
func signPayment(account *StacksAccount, requirements *types.PaymentRequirements) (string, error) {
	amount := parseAmount(requirements.Amount)

	assetInfo := types.AssetFromV2(requirements.Asset)

	v1Network, err := types.NetworkFromCAIP2(requirements.Network)
	if err != nil {
		return "", fmt.Errorf("signPayment: %w", err)
	}

	memo := fmt.Sprintf("x402:%x", time.Now().Unix())
	if len(memo) > 34 {
		memo = memo[:34]
	}

	// Determine API URL for fetching nonce.
	apiURL := account.apiBaseURL
	if apiURL == "" {
		apiURL = stackstx.APIEndpoint(v1Network)
	}

	// Stacks nodes reject broadcasts once an account chains ~25 unconfirmed
	// txs in the mempool ("TooMuchChaining"). Refuse early with an actionable
	// error instead of stacking another doomed nonce, which is how the payer
	// wallet wedged itself in the 2026-07-08 mainnet incident.
	const maxPendingChain = 20
	if depth := stackstx.PendingChainDepth(account.Address, apiURL); depth >= maxPendingChain {
		return "", fmt.Errorf(
			"signPayment: payer %s has %d unconfirmed transactions chained in the mempool (limit %d); wait for confirmations or fee-bump the pending transactions before paying again",
			account.Address, depth, maxPendingChain)
	}

	nonce, err := stackstx.FetchAccountNonce(account.Address, apiURL)
	if err != nil {
		return "", fmt.Errorf("signPayment: fetch nonce: %w", err)
	}

	fee := estimatePaymentFee(apiURL)

	var txHex string

	switch assetInfo.TokenType {
	case "sBTC", "USDCx":
		// Determine the contract to use.
		var contract types.TokenContract
		if assetInfo.TokenContract != nil {
			contract = *assetInfo.TokenContract
		} else if assetInfo.TokenType == "sBTC" {
			contract = types.DefaultSBTCContract(v1Network)
		} else {
			contract = types.DefaultUSDCXContract(v1Network)
		}

		args := [][]byte{
			stackstx.SerializeUint(amount),
			stackstx.SerializeStandardPrincipal(account.Address),
			stackstx.SerializeStandardPrincipal(requirements.PayTo),
			stackstx.SerializeOptionalSome(stackstx.SerializeBufferFromString(memo)),
		}

		txHex, err = stackstx.BuildContractCall(
			account.PrivateKey,
			contract.Address,
			contract.Name,
			"transfer",
			args,
			nonce,
			fee,
			v1Network,
		)
		if err != nil {
			return "", fmt.Errorf("signPayment: build contract call: %w", err)
		}

	default: // STX
		txHex, err = stackstx.BuildSTXTransfer(
			account.PrivateKey,
			requirements.PayTo,
			amount,
			memo,
			nonce,
			fee,
			v1Network,
		)
		if err != nil {
			return "", fmt.Errorf("signPayment: build STX transfer: %w", err)
		}
	}

	return txHex, nil
}

// encodePaymentPayload encodes a PaymentPayload as a base64 string.
func encodePaymentPayload(payload *types.PaymentPayload) (string, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode payment payload: %w", err)
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

// parseAmount extracts a uint64 from a string by accumulating digit characters.
func parseAmount(s string) uint64 {
	var result uint64
	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			result = result*10 + uint64(ch-'0')
		}
	}
	return result
}
