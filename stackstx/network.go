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
