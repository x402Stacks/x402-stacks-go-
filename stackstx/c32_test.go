package stackstx

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestC32RoundtripDeadbeef(t *testing.T) {
	data, _ := hex.DecodeString("deadbeef")
	encoded := C32Encode(data)
	decoded := C32Decode(encoded)
	if !bytes.Equal(data, decoded) {
		t.Fatalf("roundtrip failed: got %x, want %x", decoded, data)
	}
}

func TestC32RoundtripWithLeadingZeros(t *testing.T) {
	data, _ := hex.DecodeString("0000deadbeef")
	encoded := C32Encode(data)
	decoded := C32Decode(encoded)
	if !bytes.Equal(data, decoded) {
		t.Fatalf("roundtrip failed: got %x, want %x", decoded, data)
	}
	// Leading zero bytes should produce leading '0' characters.
	if len(encoded) < 2 || encoded[0] != '0' || encoded[1] != '0' {
		t.Fatalf("expected at least two leading '0' chars, got %q", encoded)
	}
}

func TestC32EncodeDecodeEmpty(t *testing.T) {
	encoded := C32Encode(nil)
	if encoded != "" {
		t.Fatalf("expected empty string for nil input, got %q", encoded)
	}
	decoded := C32Decode("")
	if len(decoded) != 0 {
		t.Fatalf("expected empty slice for empty string, got %x", decoded)
	}
}

func TestC32SingleByteRoundtrip(t *testing.T) {
	for i := 0; i < 256; i++ {
		data := []byte{byte(i)}
		encoded := C32Encode(data)
		decoded := C32Decode(encoded)
		if !bytes.Equal(data, decoded) {
			t.Fatalf("single byte roundtrip failed for %d: encoded=%q decoded=%x", i, encoded, decoded)
		}
	}
}

func TestC32DecodeNormalization(t *testing.T) {
	// O → 0, L → 1, I → 1, lowercase → uppercase
	// "O" should decode like "0", "L" and "I" like "1"
	d0 := C32Decode("0")
	dO := C32Decode("O")
	if !bytes.Equal(d0, dO) {
		t.Fatalf("O should normalize to 0: got %x vs %x", dO, d0)
	}

	d1 := C32Decode("1")
	dL := C32Decode("L")
	dI := C32Decode("I")
	if !bytes.Equal(d1, dL) {
		t.Fatalf("L should normalize to 1: got %x vs %x", dL, d1)
	}
	if !bytes.Equal(d1, dI) {
		t.Fatalf("I should normalize to 1: got %x vs %x", dI, d1)
	}
}

func TestC32CheckRoundtripVersion22(t *testing.T) {
	data, _ := hex.DecodeString("a46ff88886c2ef9762d970b4d2c63678835bd39d")
	encoded := C32CheckEncode(22, data)
	ver, decoded, err := C32CheckDecode(encoded)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ver != 22 {
		t.Fatalf("version mismatch: got %d, want 22", ver)
	}
	if !bytes.Equal(data, decoded) {
		t.Fatalf("data mismatch: got %x, want %x", decoded, data)
	}
}

func TestC32CheckInvalidChecksum(t *testing.T) {
	data, _ := hex.DecodeString("a46ff88886c2ef9762d970b4d2c63678835bd39d")
	encoded := C32CheckEncode(22, data)
	// Corrupt last character.
	runes := []rune(encoded)
	if runes[len(runes)-1] == '0' {
		runes[len(runes)-1] = '1'
	} else {
		runes[len(runes)-1] = '0'
	}
	corrupted := string(runes)
	_, _, err := C32CheckDecode(corrupted)
	if err == nil {
		t.Fatal("expected checksum error, got nil")
	}
}

func TestC32CheckVersionRange(t *testing.T) {
	data := []byte{0x01, 0x02, 0x03}
	for v := byte(0); v < 32; v++ {
		encoded := C32CheckEncode(v, data)
		ver, decoded, err := C32CheckDecode(encoded)
		if err != nil {
			t.Fatalf("version %d: unexpected error: %v", v, err)
		}
		if ver != v {
			t.Fatalf("version %d: got %d", v, ver)
		}
		if !bytes.Equal(data, decoded) {
			t.Fatalf("version %d: data mismatch", v)
		}
	}
}

func TestC32CheckVersion32Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for version 32")
		}
	}()
	C32CheckEncode(32, []byte{0x01})
}

func TestC32AddressMainnet(t *testing.T) {
	hash, _ := hex.DecodeString("a46ff88886c2ef9762d970b4d2c63678835bd39d")
	addr := C32Address(22, hash)
	if addr[0] != 'S' {
		t.Fatalf("address should start with 'S', got %q", addr)
	}
	if addr[1] != 'P' {
		t.Fatalf("mainnet address should start with 'SP', got %q", addr[:2])
	}
}

func TestC32AddressTestnet(t *testing.T) {
	hash, _ := hex.DecodeString("a46ff88886c2ef9762d970b4d2c63678835bd39d")
	addr := C32Address(26, hash)
	if addr[0] != 'S' {
		t.Fatalf("address should start with 'S', got %q", addr)
	}
	if addr[1] != 'T' {
		t.Fatalf("testnet address should start with 'ST', got %q", addr[:2])
	}
}

func TestC32AddressRoundtrip(t *testing.T) {
	hash, _ := hex.DecodeString("a46ff88886c2ef9762d970b4d2c63678835bd39d")
	addr := C32Address(22, hash)
	ver, decoded, err := C32AddressDecode(addr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ver != 22 {
		t.Fatalf("version mismatch: got %d, want 22", ver)
	}
	if !bytes.Equal(hash, decoded) {
		t.Fatalf("hash mismatch: got %x, want %x", decoded, hash)
	}
}

func TestC32AddressDecodeInvalidPrefix(t *testing.T) {
	_, _, err := C32AddressDecode("X12345")
	if err == nil {
		t.Fatal("expected error for invalid prefix")
	}
}

func TestC32AddressInvalidHash160LengthPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for invalid hash160 length")
		}
	}()
	C32Address(22, []byte{0x01, 0x02, 0x03}) // not 20 bytes
}
