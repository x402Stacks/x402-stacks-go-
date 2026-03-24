package stackstx

import (
	"encoding/binary"
)

// Payload type constants for Stacks transaction serialization.
const (
	PayloadTypeTokenTransfer = 0x00
	PayloadTypeContractCall  = 0x02
	PrincipalTypeStandard    = 0x05
	MemoMaxLength            = 34
)

// serializeStandardPrincipalForPayload serializes a Stacks address as a
// standard principal for use in payload encoding.
// Format: PrincipalTypeStandard(1) + version(1) + hash160(20) = 22 bytes.
func serializeStandardPrincipalForPayload(address string) []byte {
	version, hash160, err := C32AddressDecode(address)
	if err != nil {
		panic("payloads: invalid address: " + err.Error())
	}

	buf := make([]byte, 22)
	buf[0] = PrincipalTypeStandard
	buf[1] = version
	copy(buf[2:], hash160)
	return buf
}

// SerializeTokenTransferPayload serializes a STX token transfer payload.
// Format: PayloadTypeTokenTransfer(1) + principal(22) + amount(8 big-endian) + memo(34 zero-padded).
func SerializeTokenTransferPayload(recipient string, amount uint64, memo string) []byte {
	principal := serializeStandardPrincipalForPayload(recipient)

	// 1 (type) + 22 (principal) + 8 (amount) + 34 (memo) = 65 bytes
	buf := make([]byte, 0, 65)

	// Payload type
	buf = append(buf, PayloadTypeTokenTransfer)

	// Principal (22 bytes)
	buf = append(buf, principal...)

	// Amount (8 bytes big-endian)
	amountBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(amountBytes, amount)
	buf = append(buf, amountBytes...)

	// Memo (exactly 34 bytes, zero-padded, truncated if longer)
	memoBytes := []byte(memo)
	if len(memoBytes) > MemoMaxLength {
		memoBytes = memoBytes[:MemoMaxLength]
	}
	memoPadded := make([]byte, MemoMaxLength)
	copy(memoPadded, memoBytes)
	buf = append(buf, memoPadded...)

	return buf
}

// SerializeContractCallPayload serializes a contract call payload.
// Format: PayloadTypeContractCall(1) + version(1) + hash160(20) + contract_name_len(1) +
// contract_name + function_name_len(1) + function_name + num_args(4 big-endian) + concatenated args.
func SerializeContractCallPayload(contractAddress, contractName, functionName string, functionArgs [][]byte) []byte {
	version, hash160, err := C32AddressDecode(contractAddress)
	if err != nil {
		panic("payloads: invalid contract address: " + err.Error())
	}

	contractNameBytes := []byte(contractName)
	functionNameBytes := []byte(functionName)

	// Estimate capacity: 1 + 1 + 20 + 1 + len(contractName) + 1 + len(functionName) + 4 + args
	argsLen := 0
	for _, arg := range functionArgs {
		argsLen += len(arg)
	}
	capacity := 1 + 1 + 20 + 1 + len(contractNameBytes) + 1 + len(functionNameBytes) + 4 + argsLen

	buf := make([]byte, 0, capacity)

	// Payload type
	buf = append(buf, PayloadTypeContractCall)

	// Contract address: version(1) + hash160(20), no type prefix
	buf = append(buf, version)
	buf = append(buf, hash160...)

	// Contract name: length(1) + name
	buf = append(buf, byte(len(contractNameBytes)))
	buf = append(buf, contractNameBytes...)

	// Function name: length(1) + name
	buf = append(buf, byte(len(functionNameBytes)))
	buf = append(buf, functionNameBytes...)

	// Number of args (4 bytes big-endian)
	numArgs := make([]byte, 4)
	binary.BigEndian.PutUint32(numArgs, uint32(len(functionArgs)))
	buf = append(buf, numArgs...)

	// Concatenated args
	for _, arg := range functionArgs {
		buf = append(buf, arg...)
	}

	return buf
}
