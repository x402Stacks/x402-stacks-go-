package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"

	"github.com/x402-stacks/x402-stacks-go/v2/facilitator"
	"github.com/x402-stacks/x402-stacks-go/v2/types"
)

// contextKey is a private type used for storing payment data in request context.
type contextKey string

const paymentContextKey contextKey = "x402Payment"

// paymentResponseWriter wraps http.ResponseWriter to inject the payment-response
// header before WriteHeader is called.
type paymentResponseWriter struct {
	http.ResponseWriter
	header      string
	headerValue string
	wroteHeader bool
}

func (w *paymentResponseWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.wroteHeader = true
		if w.header != "" {
			w.ResponseWriter.Header().Set(w.header, w.headerValue)
		}
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *paymentResponseWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

// PaymentMiddleware returns net/http middleware that enforces x402 payments
// on routes defined in cfg.Routes.
func PaymentMiddleware(cfg Config) func(http.Handler) http.Handler {
	// Apply defaults
	if cfg.Timeout == 0 {
		cfg.Timeout = 30_000_000_000 // 30s in nanoseconds
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Build route key
			routeKey := r.Method + " " + r.URL.Path

			// 2. Check if route is protected
			routeCfg, ok := cfg.Routes[routeKey]
			if !ok {
				next.ServeHTTP(w, r)
				return
			}

			// Determine scheme (default to "exact")
			scheme := routeCfg.Scheme
			if scheme == "" {
				scheme = "exact"
			}

			// Build payment requirements (core fields only — no resource/description/mimeType
			// which are only used in the 402 response, not sent to the facilitator)
			requirements := types.PaymentRequirements{
				Scheme:            scheme,
				Network:           cfg.Network,
				Amount:            routeCfg.Amount,
				Asset:             routeCfg.Asset,
				PayTo:             routeCfg.PayTo,
				MaxTimeoutSeconds: int(cfg.Timeout.Seconds()),
			}

			// 3. Check for payment-signature header
			sigHeader := r.Header.Get(types.HeaderPaymentSignature)
			if sigHeader == "" {
				writePaymentRequired(w, r, requirements, routeCfg)
				return
			}

			// 4. Base64 decode and JSON unmarshal
			payloadBytes, err := base64.StdEncoding.DecodeString(sigHeader)
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{
					"error":   "invalid_payload",
					"message": "failed to decode payment-signature header: " + err.Error(),
				})
				return
			}

			var payload types.PaymentPayload
			if err := json.Unmarshal(payloadBytes, &payload); err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{
					"error":   "invalid_payload",
					"message": "failed to parse payment payload: " + err.Error(),
				})
				return
			}

			// 6. Check x402 version
			if payload.X402Version != 2 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{
					"error":   "invalid_x402_version",
					"message": "expected x402Version=2",
				})
				return
			}

			// 7. Call facilitator to settle
			client := facilitator.NewClient(cfg.FacilitatorURL)
			settleResp, err := client.Settle(&payload, &requirements)
			if err != nil || !settleResp.Success {
				// 8. Settlement failed — return 402
				writePaymentRequired(w, r, requirements, routeCfg)
				return
			}

			// 9. Success — store in context, add header, call next
			settleJSON, _ := json.Marshal(settleResp)
			settleB64 := base64.StdEncoding.EncodeToString(settleJSON)

			ctx := context.WithValue(r.Context(), paymentContextKey, settleResp)
			r = r.WithContext(ctx)

			prw := &paymentResponseWriter{
				ResponseWriter: w,
				header:         types.HeaderPaymentResponse,
				headerValue:    settleB64,
			}

			next.ServeHTTP(prw, r)
		})
	}
}

// writePaymentRequired writes a 402 response with the payment-required header and JSON body.
func writePaymentRequired(w http.ResponseWriter, r *http.Request, requirements types.PaymentRequirements, routeCfg RouteConfig) {
	// For the 402 response, include resource/description/mimeType
	acceptsReq := requirements
	acceptsReq.Resource = r.URL.Path
	acceptsReq.Description = routeCfg.Description
	acceptsReq.MimeType = routeCfg.MimeType

	pr := types.PaymentRequired{
		X402Version: 2,
		Resource: types.ResourceInfo{
			URL:         r.URL.Path,
			Description: routeCfg.Description,
			MimeType:    routeCfg.MimeType,
		},
		Accepts: []types.PaymentRequirements{acceptsReq},
	}

	prJSON, _ := json.Marshal(pr)
	prB64 := base64.StdEncoding.EncodeToString(prJSON)

	w.Header().Set(types.HeaderPaymentRequired, prB64)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusPaymentRequired)
	w.Write(prJSON)
}

// GetPayment retrieves the *types.SettleResponse stored in the request context
// by the PaymentMiddleware. Returns nil if no payment was processed.
func GetPayment(r *http.Request) *types.SettleResponse {
	val := r.Context().Value(paymentContextKey)
	if val == nil {
		return nil
	}
	resp, ok := val.(*types.SettleResponse)
	if !ok {
		return nil
	}
	return resp
}
