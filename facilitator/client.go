// Package facilitator provides a client for communicating with an x402
// facilitator service that handles payment verification and settlement.
package facilitator

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/x402-stacks/x402-stacks-go/v2/types"
)

// SupportedKind describes a payment scheme/network combination the facilitator supports.
type SupportedKind struct {
	X402Version int            `json:"x402Version"`
	Scheme      string         `json:"scheme"`
	Network     string         `json:"network"`
	Extra       map[string]any `json:"extra,omitempty"`
}

// SupportedResponse is the response from GET /supported.
type SupportedResponse struct {
	Kinds      []SupportedKind     `json:"kinds"`
	Extensions []string            `json:"extensions"`
	Signers    map[string][]string `json:"signers"`
}

// Client communicates with an x402 facilitator service.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient creates a new facilitator Client. The facilitatorURL has any
// trailing slash trimmed, and the HTTP client uses a 30-second timeout.
func NewClient(facilitatorURL string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(facilitatorURL, "/"),
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// post sends a JSON-encoded POST request and returns the response body bytes,
// HTTP status code, and any transport-level error.
func (c *Client) post(path string, body interface{}) ([]byte, int, error) {
	jsonBytes, err := json.Marshal(body)
	if err != nil {
		return nil, 0, err
	}

	req, err := http.NewRequest(http.MethodPost, c.BaseURL+path, bytes.NewReader(jsonBytes))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return respBody, resp.StatusCode, nil
}

// Verify sends a payment payload and requirements to the facilitator for
// verification. On any HTTP or parse error, it returns a VerifyResponse with
// IsValid=false. It never returns a Go error for HTTP-level failures.
func (c *Client) Verify(payload *types.PaymentPayload, requirements *types.PaymentRequirements) (*types.VerifyResponse, error) {
	facReq := types.FacilitatorRequest{
		X402Version:         2,
		PaymentPayload:      *payload,
		PaymentRequirements: *requirements,
	}

	body, statusCode, err := c.post("/verify", facReq)
	if err != nil {
		return &types.VerifyResponse{IsValid: false, InvalidReason: err.Error()}, nil
	}

	var resp types.VerifyResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return &types.VerifyResponse{IsValid: false, InvalidReason: "failed to parse facilitator response"}, nil
	}

	if statusCode >= 400 {
		if resp.InvalidReason == "" {
			resp.InvalidReason = "facilitator returned HTTP " + http.StatusText(statusCode)
		}
		resp.IsValid = false
		return &resp, nil
	}

	return &resp, nil
}

// Settle sends a payment payload and requirements to the facilitator for
// settlement. On any HTTP or parse error, it returns a SettleResponse with
// Success=false. It never returns a Go error for HTTP-level failures.
func (c *Client) Settle(payload *types.PaymentPayload, requirements *types.PaymentRequirements) (*types.SettleResponse, error) {
	facReq := types.FacilitatorRequest{
		X402Version:         2,
		PaymentPayload:      *payload,
		PaymentRequirements: *requirements,
	}

	body, statusCode, err := c.post("/settle", facReq)
	if err != nil {
		return &types.SettleResponse{Success: false, ErrorReason: err.Error()}, nil
	}

	var resp types.SettleResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return &types.SettleResponse{Success: false, ErrorReason: "failed to parse facilitator response"}, nil
	}

	if statusCode >= 400 {
		resp.Success = false
		return &resp, nil
	}

	return &resp, nil
}

// Supported queries the facilitator for its supported payment kinds, extensions,
// and signers. On any failure, it returns an empty SupportedResponse. It never
// returns a Go error.
func (c *Client) Supported() (*SupportedResponse, error) {
	req, err := http.NewRequest(http.MethodGet, c.BaseURL+"/supported", nil)
	if err != nil {
		return &SupportedResponse{}, nil
	}

	httpResp, err := c.HTTPClient.Do(req)
	if err != nil {
		return &SupportedResponse{}, nil
	}
	defer httpResp.Body.Close()

	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return &SupportedResponse{}, nil
	}

	if httpResp.StatusCode >= 400 {
		return &SupportedResponse{}, nil
	}

	var resp SupportedResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return &SupportedResponse{}, nil
	}

	return &resp, nil
}
