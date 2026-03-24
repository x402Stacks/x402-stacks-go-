// Package stackstx provides Stacks blockchain primitives for the x402-stacks-go SDK.
package stackstx

import (
	"crypto/sha256"
	"errors"
	"math/big"
	"strings"
)

// c32Alphabet is the Crockford Base32 alphabet used by Stacks addresses.
const c32Alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// c32 lookup table: maps byte value of character to its c32 index (0-31), or -1 if invalid.
var c32Lookup [256]int8

func init() {
	for i := range c32Lookup {
		c32Lookup[i] = -1
	}
	for i, ch := range c32Alphabet {
		c32Lookup[ch] = int8(i)
	}
}

// doubleSHA256 returns sha256(sha256(data)).
func doubleSHA256(data []byte) [32]byte {
	first := sha256.Sum256(data)
	return sha256.Sum256(first[:])
}

// C32Encode encodes raw bytes to a c32 string (no checksum).
// Leading zero bytes are preserved as leading '0' characters.
func C32Encode(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	// Count leading zero bytes.
	leadingZeros := 0
	for _, b := range data {
		if b != 0 {
			break
		}
		leadingZeros++
	}

	// Convert data to a big.Int.
	n := new(big.Int).SetBytes(data)
	zero := big.NewInt(0)
	base := big.NewInt(32)
	mod := new(big.Int)

	var result []byte

	for n.Cmp(zero) > 0 {
		n.DivMod(n, base, mod)
		result = append(result, c32Alphabet[mod.Int64()])
	}

	// Reverse result.
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	// Prepend leading zeros.
	prefix := make([]byte, leadingZeros)
	for i := range prefix {
		prefix[i] = '0'
	}

	return string(append(prefix, result...))
}

// normalizeC32 uppercases the string and replaces O→0, L→1, I→1.
func normalizeC32(s string) string {
	s = strings.ToUpper(s)
	s = strings.ReplaceAll(s, "O", "0")
	s = strings.ReplaceAll(s, "L", "1")
	s = strings.ReplaceAll(s, "I", "1")
	return s
}

// C32Decode decodes a c32 string to bytes.
// Leading '0' characters in the string are preserved as leading zero bytes.
func C32Decode(s string) []byte {
	if len(s) == 0 {
		return []byte{}
	}

	s = normalizeC32(s)

	// Count leading zeros.
	leadingZeros := 0
	for _, ch := range s {
		if ch != '0' {
			break
		}
		leadingZeros++
	}

	// Convert from base-32 to big.Int.
	n := new(big.Int)
	base := big.NewInt(32)
	for _, ch := range s {
		idx := c32Lookup[byte(ch)]
		if idx < 0 {
			// Skip invalid characters (shouldn't happen in valid input).
			continue
		}
		n.Mul(n, base)
		n.Add(n, big.NewInt(int64(idx)))
	}

	dataBytes := n.Bytes() // big-endian, no leading zeros

	// Prepend leading zero bytes.
	result := make([]byte, leadingZeros+len(dataBytes))
	copy(result[leadingZeros:], dataBytes)

	return result
}

// C32CheckEncode encodes data with a version byte (0-31) and a double-SHA256 checksum.
// Format: version_char + c32encode(data + checksum[0:4]).
// Panics if version >= 32.
func C32CheckEncode(version byte, data []byte) string {
	if version >= 32 {
		panic("c32check: version must be 0-31")
	}

	// Compute checksum: doubleSHA256(version_byte + data)[:4].
	checksumInput := make([]byte, 1+len(data))
	checksumInput[0] = version
	copy(checksumInput[1:], data)
	hash := doubleSHA256(checksumInput)
	checksum := hash[:4]

	// Payload = data + checksum.
	payload := make([]byte, len(data)+4)
	copy(payload, data)
	copy(payload[len(data):], checksum)

	// Version character.
	versionChar := c32Alphabet[version]

	return string(versionChar) + C32Encode(payload)
}

// C32CheckDecode decodes a c32check string. The first character is the version.
// Returns (version, data, error). Returns an error if the checksum is invalid.
func C32CheckDecode(s string) (byte, []byte, error) {
	if len(s) == 0 {
		return 0, nil, errors.New("c32check: empty string")
	}

	s = normalizeC32(s)

	// First character is the version.
	versionChar := s[0]
	idx := c32Lookup[versionChar]
	if idx < 0 || idx >= 32 {
		return 0, nil, errors.New("c32check: invalid version character")
	}
	version := byte(idx)

	// Decode the rest.
	payload := C32Decode(s[1:])

	if len(payload) < 4 {
		return 0, nil, errors.New("c32check: payload too short for checksum")
	}

	// Split into data and checksum.
	data := payload[:len(payload)-4]
	checksum := payload[len(payload)-4:]

	// Verify checksum.
	checksumInput := make([]byte, 1+len(data))
	checksumInput[0] = version
	copy(checksumInput[1:], data)
	hash := doubleSHA256(checksumInput)
	expectedChecksum := hash[:4]

	if !bytesEqual(checksum, expectedChecksum) {
		return 0, nil, errors.New("c32check: checksum mismatch")
	}

	return version, data, nil
}

// bytesEqual returns true if a and b have the same contents.
func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// C32Address creates a Stacks address string: "S" + C32CheckEncode(version, hash160).
// hash160 must be exactly 20 bytes. Panics otherwise.
func C32Address(version byte, hash160 []byte) string {
	if len(hash160) != 20 {
		panic("c32address: hash160 must be exactly 20 bytes")
	}
	return "S" + C32CheckEncode(version, hash160)
}

// C32AddressDecode decodes a Stacks address string. It must start with 'S'.
// Returns (version, hash160, error).
func C32AddressDecode(address string) (byte, []byte, error) {
	if len(address) == 0 || address[0] != 'S' {
		return 0, nil, errors.New("c32address: address must start with 'S'")
	}
	return C32CheckDecode(address[1:])
}
