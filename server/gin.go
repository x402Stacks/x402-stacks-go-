package server

import (
	"encoding/base64"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/x402-stacks/x402-stacks-go/v2/facilitator"
	"github.com/x402-stacks/x402-stacks-go/v2/types"
)

const ginPaymentKey = "x402Payment"

// GinPaymentMiddleware returns Gin middleware that enforces x402 payments
// on routes defined in cfg.Routes.
func GinPaymentMiddleware(cfg Config) gin.HandlerFunc {
	// Apply defaults
	if cfg.Timeout == 0 {
		cfg.Timeout = 30_000_000_000 // 30s in nanoseconds
	}

	return func(c *gin.Context) {
		// 1. Build route key
		routeKey := c.Request.Method + " " + c.Request.URL.Path

		// 2. Check if route is protected
		routeCfg, ok := cfg.Routes[routeKey]
		if !ok {
			c.Next()
			return
		}

		// Determine scheme (default to "exact")
		scheme := routeCfg.Scheme
		if scheme == "" {
			scheme = "exact"
		}

		// Build payment requirements
		requirements := types.PaymentRequirements{
			Scheme:            scheme,
			Network:           cfg.Network,
			Amount:            routeCfg.Amount,
			Asset:             routeCfg.Asset,
			PayTo:             routeCfg.PayTo,
			MaxTimeoutSeconds: int(cfg.Timeout.Seconds()),
			Resource:          c.Request.URL.Path,
			Description:       routeCfg.Description,
			MimeType:          routeCfg.MimeType,
		}

		// 3. Check for payment-signature header
		sigHeader := c.GetHeader(types.HeaderPaymentSignature)
		if sigHeader == "" {
			writeGinPaymentRequired(c, requirements)
			return
		}

		// 4. Base64 decode and JSON unmarshal
		payloadBytes, err := base64.StdEncoding.DecodeString(sigHeader)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_payload",
				"message": "failed to decode payment-signature header: " + err.Error(),
			})
			c.Abort()
			return
		}

		var payload types.PaymentPayload
		if err := json.Unmarshal(payloadBytes, &payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_payload",
				"message": "failed to parse payment payload: " + err.Error(),
			})
			c.Abort()
			return
		}

		// 6. Check x402 version
		if payload.X402Version != 2 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_x402_version",
				"message": "expected x402Version=2",
			})
			c.Abort()
			return
		}

		// 7. Call facilitator to settle
		client := facilitator.NewClient(cfg.FacilitatorURL)
		settleResp, err := client.Settle(&payload, &requirements)
		if err != nil || !settleResp.Success {
			// 8. Settlement failed — return 402
			writeGinPaymentRequired(c, requirements)
			return
		}

		// 9. Success — store in context, add header, call next
		settleJSON, _ := json.Marshal(settleResp)
		settleB64 := base64.StdEncoding.EncodeToString(settleJSON)

		c.Set(ginPaymentKey, settleResp)
		c.Header(types.HeaderPaymentResponse, settleB64)
		c.Next()
	}
}

// writeGinPaymentRequired writes a 402 response with the payment-required header and JSON body.
func writeGinPaymentRequired(c *gin.Context, requirements types.PaymentRequirements) {
	pr := types.PaymentRequired{
		X402Version: 2,
		Resource: types.ResourceInfo{
			URL:         c.Request.URL.Path,
			Description: requirements.Description,
			MimeType:    requirements.MimeType,
		},
		Accepts: []types.PaymentRequirements{requirements},
	}

	prJSON, _ := json.Marshal(pr)
	prB64 := base64.StdEncoding.EncodeToString(prJSON)

	c.Header(types.HeaderPaymentRequired, prB64)
	c.JSON(http.StatusPaymentRequired, pr)
	c.Abort()
}

// GetGinPayment retrieves the *types.SettleResponse stored in the Gin context
// by GinPaymentMiddleware. Returns nil if no payment was processed.
func GetGinPayment(c *gin.Context) *types.SettleResponse {
	val, exists := c.Get(ginPaymentKey)
	if !exists {
		return nil
	}
	resp, ok := val.(*types.SettleResponse)
	if !ok {
		return nil
	}
	return resp
}
