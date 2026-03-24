package stackstx

import "encoding/hex"

// BuildSTXTransfer builds a signed STX token transfer transaction and returns
// the hex-encoded signed transaction bytes.
//
// Parameters:
//   - privateKey: hex-encoded private key (with or without "0x" prefix / "01" suffix)
//   - recipient: Stacks address of the recipient
//   - amount: amount of microSTX to transfer
//   - memo: optional memo string (max 34 bytes, zero-padded)
//   - nonce: sender account nonce
//   - fee: transaction fee in microSTX
//   - network: "mainnet" or "testnet"
func BuildSTXTransfer(privateKey, recipient string, amount uint64, memo string, nonce, fee uint64, network string) (string, error) {
	version, chainID := GetTxParams(network)
	payload := SerializeTokenTransferPayload(recipient, amount, memo)
	postConditions := EmptyPostConditions()

	txBytes, err := SignTransaction(privateKey, version, chainID, nonce, fee, AnchorModeAny, PostConditionModeAllow, postConditions, payload)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(txBytes), nil
}

// BuildContractCall builds a signed contract call transaction and returns
// the hex-encoded signed transaction bytes.
//
// Parameters:
//   - privateKey: hex-encoded private key (with or without "0x" prefix / "01" suffix)
//   - contractAddress: Stacks address that deployed the contract
//   - contractName: name of the contract
//   - functionName: name of the function to call
//   - functionArgs: pre-serialized Clarity values for the function arguments
//   - nonce: sender account nonce
//   - fee: transaction fee in microSTX
//   - network: "mainnet" or "testnet"
func BuildContractCall(privateKey, contractAddress, contractName, functionName string, functionArgs [][]byte, nonce, fee uint64, network string) (string, error) {
	version, chainID := GetTxParams(network)
	payload := SerializeContractCallPayload(contractAddress, contractName, functionName, functionArgs)
	postConditions := EmptyPostConditions()

	txBytes, err := SignTransaction(privateKey, version, chainID, nonce, fee, AnchorModeAny, PostConditionModeAllow, postConditions, payload)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(txBytes), nil
}
