package stackstx

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// APIEndpoint returns the Hiro API base URL for the given network name.
// "mainnet" maps to the production endpoint; anything else defaults to testnet.
func APIEndpoint(network string) string {
	if network == "mainnet" {
		return "https://api.hiro.so"
	}
	return "https://api.testnet.hiro.so"
}

// FetchAccountNonce retrieves the current nonce for a Stacks address from the
// given API base URL. It calls GET {apiBaseURL}/v2/accounts/{address}?proof=0
// and returns the "nonce" field from the JSON response.
func FetchAccountNonce(address, apiBaseURL string) (uint64, error) {
	url := fmt.Sprintf("%s/v2/accounts/%s?proof=0", strings.TrimRight(apiBaseURL, "/"), address)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 0, fmt.Errorf("fetching account nonce: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("fetching account nonce: status %d", resp.StatusCode)
	}

	var result struct {
		Nonce uint64 `json:"nonce"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("decoding account nonce response: %w", err)
	}
	return result.Nonce, nil
}

// defaultFee is the fallback fee returned when the fee estimation endpoint
// is unreachable or returns an unexpected response.
const defaultFee uint64 = 200

// FetchEstimatedFee retrieves the estimated transfer fee from the given API
// base URL. It calls GET {apiBaseURL}/v2/fees/transfer and parses the response
// body as a uint64. On any error it falls back to 200.
func FetchEstimatedFee(apiBaseURL string) uint64 {
	url := fmt.Sprintf("%s/v2/fees/transfer", strings.TrimRight(apiBaseURL, "/"))

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return defaultFee
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return defaultFee
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return defaultFee
	}

	fee, err := strconv.ParseUint(strings.TrimSpace(string(body)), 10, 64)
	if err != nil {
		return defaultFee
	}
	return fee
}

// FetchEstimatedFeeE is like FetchEstimatedFee but returns errors instead of
// silently falling back to defaultFee, so callers can apply their own policy.
// The returned value is the node's PER-BYTE transfer fee rate, not a total fee.
func FetchEstimatedFeeE(apiBaseURL string) (uint64, error) {
	url := fmt.Sprintf("%s/v2/fees/transfer", strings.TrimRight(apiBaseURL, "/"))

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 0, fmt.Errorf("fetching estimated fee: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("fetching estimated fee: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64))
	if err != nil {
		return 0, fmt.Errorf("reading estimated fee response: %w", err)
	}

	rate, err := strconv.ParseUint(strings.TrimSpace(string(body)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parsing estimated fee %q: %w", strings.TrimSpace(string(body)), err)
	}
	return rate, nil
}

// PendingChainDepth reports how many unconfirmed transactions the address has
// chained in the mempool, via GET {apiBaseURL}/extended/v1/address/{addr}/nonces
// (Hiro extended API). It is advisory: any transport, status, or decode failure
// returns 0 so callers never block payments on an observability endpoint.
//
// Stacks nodes reject broadcasts once an account chains ~25 unconfirmed txs
// ("TooMuchChaining"); callers should stop signing well before that.
func PendingChainDepth(address, apiBaseURL string) uint64 {
	url := fmt.Sprintf("%s/extended/v1/address/%s/nonces", strings.TrimRight(apiBaseURL, "/"), address)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0
	}

	var result struct {
		LastMempoolTxNonce  *uint64 `json:"last_mempool_tx_nonce"`
		LastExecutedTxNonce *uint64 `json:"last_executed_tx_nonce"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0
	}
	if result.LastMempoolTxNonce == nil || result.LastExecutedTxNonce == nil {
		return 0
	}
	if *result.LastMempoolTxNonce <= *result.LastExecutedTxNonce {
		return 0
	}
	return *result.LastMempoolTxNonce - *result.LastExecutedTxNonce
}
