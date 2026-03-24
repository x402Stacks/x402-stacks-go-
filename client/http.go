package client

import (
	"net/http"

	"github.com/x402-stacks/x402-stacks-go/v2/types"
)

// PaymentTransport is an http.RoundTripper that automatically handles x402
// payment flows. When a server responds with 402 Payment Required, it signs
// a Stacks transaction and retries the request with the payment proof.
type PaymentTransport struct {
	Base    http.RoundTripper
	Account *StacksAccount
}

// RoundTrip executes the HTTP request and, if the server responds with 402,
// automatically signs a payment transaction and retries.
func (t *PaymentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}

	// Execute the original request.
	resp, err := base.RoundTrip(req)
	if err != nil {
		return nil, err
	}

	// If not 402, return as-is.
	if resp.StatusCode != http.StatusPaymentRequired {
		return resp, nil
	}

	// Get the payment-required header.
	prHeader := resp.Header.Get(types.HeaderPaymentRequired)
	if prHeader == "" {
		return resp, nil
	}

	// Decode the payment requirements.
	pr, err := decodePaymentRequired(prHeader)
	if err != nil {
		return resp, nil
	}

	// Find a matching payment option.
	option := selectPaymentOption(pr.Accepts, t.Account)
	if option == nil {
		return resp, nil
	}

	// Sign the payment.
	txHex, err := signPayment(t.Account, option)
	if err != nil {
		return resp, nil
	}

	// Build the payment payload (matches Python SDK's PaymentPayloadV2 format).
	accepted := types.PaymentRequirements{
		Scheme:            option.Scheme,
		Network:           option.Network,
		Amount:            option.Amount,
		Asset:             option.Asset,
		PayTo:             option.PayTo,
		MaxTimeoutSeconds: option.MaxTimeoutSeconds,
	}
	payload := &types.PaymentPayload{
		X402Version: 2,
		Payload:     types.StacksPayload{Transaction: txHex},
		Accepted:    accepted,
	}

	encoded, err := encodePaymentPayload(payload)
	if err != nil {
		return resp, nil
	}

	// Close the 402 response body.
	resp.Body.Close()

	// Clone the request and set the payment-signature header.
	retryReq := req.Clone(req.Context())
	retryReq.Header.Set(types.HeaderPaymentSignature, encoded)

	// If the original request had a body, we need GetBody to recreate it.
	if req.GetBody != nil {
		body, err := req.GetBody()
		if err != nil {
			return nil, err
		}
		retryReq.Body = body
	}

	// Retry the request.
	return base.RoundTrip(retryReq)
}

// NewPaymentClient creates a new http.Client that automatically handles
// x402 payment flows using the given StacksAccount.
func NewPaymentClient(account *StacksAccount) *http.Client {
	return &http.Client{
		Transport: &PaymentTransport{
			Account: account,
		},
	}
}

// NewPaymentClientFrom wraps an existing http.Client with x402 payment
// handling, preserving the base client's transport configuration.
func NewPaymentClientFrom(base *http.Client, account *StacksAccount) *http.Client {
	var baseTransport http.RoundTripper
	if base != nil {
		baseTransport = base.Transport
	}
	return &http.Client{
		Transport: &PaymentTransport{
			Base:    baseTransport,
			Account: account,
		},
	}
}
