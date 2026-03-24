package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/x402-stacks/x402-stacks-go/v2/server"
	"github.com/x402-stacks/x402-stacks-go/v2/types"
)

func main() {
	r := gin.Default()

	cfg := server.Config{
		Network:        types.NetworkTestnet,
		FacilitatorURL: "https://x402-facilitator.example.com",
		Routes: map[string]server.RouteConfig{
			"GET /weather": {
				Amount:      "1000",
				Asset:       "STX",
				PayTo:       os.Getenv("STACKS_ADDRESS"),
				Description: "Get weather data",
				MimeType:    "application/json",
			},
		},
	}

	r.Use(server.GinPaymentMiddleware(cfg))

	r.GET("/weather", func(c *gin.Context) {
		payment := server.GetGinPayment(c)
		payer := ""
		if payment != nil {
			payer = payment.Payer
		}
		c.JSON(http.StatusOK, gin.H{
			"weather":     "sunny",
			"temperature": 70,
			"paidBy":      payer,
		})
	})

	r.Run(":8080")
}
