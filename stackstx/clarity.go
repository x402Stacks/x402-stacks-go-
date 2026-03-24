package stackstx

import "encoding/binary"

// Clarity value type identifiers.
const (
	ClarityTypeUint              = 0x01
	ClarityTypeBuffer            = 0x02
	ClarityTypeStandardPrincipal = 0x05
	ClarityTypeContractPrincipal = 0x06
	ClarityTypeOptionalNone      = 0x09
	ClarityTypeOptionalSome      = 0x0A
)

// SerializeUint serializes a uint64 as a Clarity uint value.
// Format: type_id(1) + value(16 big-endian). Total 17 bytes.
// The uint64 value occupies the last 8 bytes of the 16-byte field;
// the first 8 bytes are zeros.
func SerializeUint(value uint64) []byte {
	buf := make([]byte, 17)
	buf[0] = ClarityTypeUint
	// value goes in the last 8 bytes of the 16-byte field (indices 9..16).
	binary.BigEndian.PutUint64(buf[9:17], value)
	return buf
}

// SerializeStandardPrincipal serializes a Stacks standard principal address.
// Format: type_id(1) + version(1) + hash160(20). Total 22 bytes.
func SerializeStandardPrincipal(address string) []byte {
	version, hash160, err := C32AddressDecode(address)
	if err != nil {
		panic("clarity: invalid address: " + err.Error())
	}
	buf := make([]byte, 22)
	buf[0] = ClarityTypeStandardPrincipal
	buf[1] = version
	copy(buf[2:22], hash160)
	return buf
}

// SerializeContractPrincipal serializes a Stacks contract principal.
// Format: type_id(1) + version(1) + hash160(20) + name_len(1) + name(n).
func SerializeContractPrincipal(address string, contractName string) []byte {
	version, hash160, err := C32AddressDecode(address)
	if err != nil {
		panic("clarity: invalid address: " + err.Error())
	}
	nameBytes := []byte(contractName)
	buf := make([]byte, 1+1+20+1+len(nameBytes))
	buf[0] = ClarityTypeContractPrincipal
	buf[1] = version
	copy(buf[2:22], hash160)
	buf[22] = byte(len(nameBytes))
	copy(buf[23:], nameBytes)
	return buf
}

// SerializeOptionalNone serializes a Clarity optional-none value.
// Returns a single byte: ClarityTypeOptionalNone.
func SerializeOptionalNone() []byte {
	return []byte{ClarityTypeOptionalNone}
}

// SerializeOptionalSome serializes a Clarity optional-some value.
// Format: ClarityTypeOptionalSome + inner.
func SerializeOptionalSome(inner []byte) []byte {
	buf := make([]byte, 1+len(inner))
	buf[0] = ClarityTypeOptionalSome
	copy(buf[1:], inner)
	return buf
}

// SerializeBuffer serializes raw bytes as a Clarity buffer value.
// Format: type_id(1) + length(4 big-endian) + data.
func SerializeBuffer(data []byte) []byte {
	buf := make([]byte, 1+4+len(data))
	buf[0] = ClarityTypeBuffer
	binary.BigEndian.PutUint32(buf[1:5], uint32(len(data)))
	copy(buf[5:], data)
	return buf
}

// SerializeBufferFromString serializes a string as a Clarity buffer value.
func SerializeBufferFromString(text string) []byte {
	return SerializeBuffer([]byte(text))
}
