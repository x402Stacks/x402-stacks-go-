package stackstx

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestSerializeUintZero(t *testing.T) {
	result := SerializeUint(0)
	if len(result) != 17 {
		t.Fatalf("expected 17 bytes, got %d", len(result))
	}
	if result[0] != ClarityTypeUint {
		t.Fatalf("expected first byte %#02x, got %#02x", ClarityTypeUint, result[0])
	}
	for i := 1; i < 17; i++ {
		if result[i] != 0 {
			t.Fatalf("expected zero at index %d, got %#02x", i, result[i])
		}
	}
}

func TestSerializeUintOne(t *testing.T) {
	result := SerializeUint(1)
	if len(result) != 17 {
		t.Fatalf("expected 17 bytes, got %d", len(result))
	}
	if result[16] != 1 {
		t.Fatalf("expected last byte 1, got %d", result[16])
	}
	// Preceding 15 bytes (index 0..15) should be zero except index 0 is the type.
	if result[0] != ClarityTypeUint {
		t.Fatalf("expected type byte %#02x, got %#02x", ClarityTypeUint, result[0])
	}
	for i := 1; i < 16; i++ {
		if result[i] != 0 {
			t.Fatalf("expected zero at index %d, got %#02x", i, result[i])
		}
	}
}

func TestSerializeUintOneMillion(t *testing.T) {
	result := SerializeUint(1_000_000)
	if len(result) != 17 {
		t.Fatalf("expected 17 bytes, got %d", len(result))
	}
	if result[0] != ClarityTypeUint {
		t.Fatalf("expected type byte %#02x, got %#02x", ClarityTypeUint, result[0])
	}
	// Value is in the last 8 bytes (indices 9..16), big-endian.
	var val uint64
	val = binary.BigEndian.Uint64(result[9:17])
	if val != 1_000_000 {
		t.Fatalf("expected value 1000000, got %d", val)
	}
	// First 8 bytes of the value field (indices 1..8) should be zero for uint64 range.
	for i := 1; i <= 8; i++ {
		if result[i] != 0 {
			t.Fatalf("expected zero at index %d, got %#02x", i, result[i])
		}
	}
}

func TestSerializeStandardPrincipal(t *testing.T) {
	// Address derived from private key edf9aee84d9b7abc145504dde6726c64f369d37ee34ced614f76c2dcb7004497 on testnet.
	addr := "ST36ZR8E4S9N8DVFJHG1D1X2RAQWWKGH41XTA7ZT2"
	result := SerializeStandardPrincipal(addr)
	if len(result) != 22 {
		t.Fatalf("expected 22 bytes, got %d", len(result))
	}
	if result[0] != ClarityTypeStandardPrincipal {
		t.Fatalf("expected type byte %#02x, got %#02x", ClarityTypeStandardPrincipal, result[0])
	}
	// Version byte for testnet is 26.
	if result[1] != 26 {
		t.Fatalf("expected version 26, got %d", result[1])
	}
	// Verify the hash160 is 20 bytes.
	hash160 := result[2:22]
	if len(hash160) != 20 {
		t.Fatalf("expected 20 byte hash160, got %d", len(hash160))
	}
}

func TestSerializeContractPrincipal(t *testing.T) {
	addr := "ST36ZR8E4S9N8DVFJHG1D1X2RAQWWKGH41XTA7ZT2"
	contractName := "my-contract"
	result := SerializeContractPrincipal(addr, contractName)
	// type(1) + version(1) + hash160(20) + name_len(1) + name(11) = 34
	expectedLen := 1 + 1 + 20 + 1 + len(contractName)
	if len(result) != expectedLen {
		t.Fatalf("expected %d bytes, got %d", expectedLen, len(result))
	}
	if result[0] != ClarityTypeContractPrincipal {
		t.Fatalf("expected type byte %#02x, got %#02x", ClarityTypeContractPrincipal, result[0])
	}
	if result[1] != 26 {
		t.Fatalf("expected version 26, got %d", result[1])
	}
	nameLen := result[22]
	if int(nameLen) != len(contractName) {
		t.Fatalf("expected name length %d, got %d", len(contractName), nameLen)
	}
	name := string(result[23:])
	if name != contractName {
		t.Fatalf("expected contract name %q, got %q", contractName, name)
	}
}

func TestSerializeOptionalNone(t *testing.T) {
	result := SerializeOptionalNone()
	if len(result) != 1 {
		t.Fatalf("expected 1 byte, got %d", len(result))
	}
	if result[0] != ClarityTypeOptionalNone {
		t.Fatalf("expected byte %#02x, got %#02x", ClarityTypeOptionalNone, result[0])
	}
}

func TestSerializeOptionalSome(t *testing.T) {
	inner := SerializeUint(42)
	result := SerializeOptionalSome(inner)
	if len(result) != 1+len(inner) {
		t.Fatalf("expected %d bytes, got %d", 1+len(inner), len(result))
	}
	if result[0] != ClarityTypeOptionalSome {
		t.Fatalf("expected type byte %#02x, got %#02x", ClarityTypeOptionalSome, result[0])
	}
	if !bytes.Equal(result[1:], inner) {
		t.Fatalf("inner bytes mismatch")
	}
}

func TestSerializeBufferEmpty(t *testing.T) {
	result := SerializeBuffer(nil)
	if len(result) != 5 {
		t.Fatalf("expected 5 bytes, got %d", len(result))
	}
	if result[0] != ClarityTypeBuffer {
		t.Fatalf("expected type byte %#02x, got %#02x", ClarityTypeBuffer, result[0])
	}
	// 4-byte length should be zero.
	length := binary.BigEndian.Uint32(result[1:5])
	if length != 0 {
		t.Fatalf("expected length 0, got %d", length)
	}
}

func TestSerializeBufferHello(t *testing.T) {
	data := []byte("hello")
	result := SerializeBuffer(data)
	expectedLen := 1 + 4 + len(data)
	if len(result) != expectedLen {
		t.Fatalf("expected %d bytes, got %d", expectedLen, len(result))
	}
	if result[0] != ClarityTypeBuffer {
		t.Fatalf("expected type byte %#02x, got %#02x", ClarityTypeBuffer, result[0])
	}
	length := binary.BigEndian.Uint32(result[1:5])
	if length != uint32(len(data)) {
		t.Fatalf("expected length %d, got %d", len(data), length)
	}
	if !bytes.Equal(result[5:], data) {
		t.Fatalf("data mismatch: got %x, want %x", result[5:], data)
	}
}

func TestSerializeBufferFromStringHello(t *testing.T) {
	fromString := SerializeBufferFromString("hello")
	fromBuffer := SerializeBuffer([]byte("hello"))
	if !bytes.Equal(fromString, fromBuffer) {
		t.Fatalf("SerializeBufferFromString and SerializeBuffer should produce same result")
	}
}
