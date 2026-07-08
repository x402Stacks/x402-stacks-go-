package client

import "github.com/x402Stacks/x402-stacks-go/v2/stackstx"

const (
	// estimatedTxSizeBytes approximates a signed payment transaction.
	// Observed STX transfers are 180 bytes; contract calls (sBTC/USDCx)
	// run larger, so round up. Overestimating only raises the fee slightly.
	estimatedTxSizeBytes uint64 = 256

	// minPaymentFee is the total-fee floor in microSTX. During the
	// 2026-07-08 mainnet incident, 376 µSTX payments sat unconfirmed for
	// hours (wedging the payer at the TooMuchChaining limit) while a
	// 1147 µSTX tx confirmed; 3000 gives comfortable headroom and costs
	// a negligible 0.003 STX per payment.
	minPaymentFee uint64 = 3000

	// maxPaymentFee caps the total fee against a runaway or malicious
	// fee endpoint.
	maxPaymentFee uint64 = 100_000 // 0.1 STX
)

// estimatePaymentFee returns the total fee in microSTX for a payment
// transaction: the node's per-byte transfer rate times an estimated tx size,
// clamped to [minPaymentFee, maxPaymentFee]. Estimation failures fall back to
// the floor — never below it, and never to a fixed uncompetitive value.
func estimatePaymentFee(apiBaseURL string) uint64 {
	rate, err := stackstx.FetchEstimatedFeeE(apiBaseURL)
	if err != nil {
		return minPaymentFee
	}
	if rate > maxPaymentFee/estimatedTxSizeBytes { // avoid uint64 overflow
		return maxPaymentFee
	}
	fee := rate * estimatedTxSizeBytes
	if fee < minPaymentFee {
		return minPaymentFee
	}
	return fee
}
