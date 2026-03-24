package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/x402-stacks/x402-stacks-go/v2/client"
	"github.com/x402-stacks/x402-stacks-go/v2/types"
)

func main() {
	account, err := client.PrivateKeyToAccount(
		os.Getenv("STACKS_PRIVATE_KEY"),
		types.NetworkTestnet,
	)
	if err != nil {
		fmt.Printf("Failed to create account: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Account address: %s\n", account.Address)

	httpClient := client.NewPaymentClient(account)

	resp, err := httpClient.Get("http://localhost:8080/weather")
	if err != nil {
		fmt.Printf("Request failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var data map[string]any
	json.NewDecoder(resp.Body).Decode(&data)
	fmt.Printf("Response: %+v\n", data)

	if h := resp.Header.Get(types.HeaderPaymentResponse); h != "" {
		fmt.Println("Payment settled successfully!")
	}
}
