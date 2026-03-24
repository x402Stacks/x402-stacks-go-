package stackstx

import (
	"bytes"
	"strings"
	"testing"
)

const testPrivateKeyHex = "edf9aee84d9b7abc145504dde6726c64f369d37ee34ced614f76c2dcb7004497"

func TestCleanPrivateKeyHex_StripPrefix(t *testing.T) {
	cleaned := cleanPrivateKeyHex("0x" + testPrivateKeyHex)
	if cleaned != testPrivateKeyHex {
		t.Fatalf("expected 0x prefix stripped, got %q", cleaned)
	}
}

func TestCleanPrivateKeyHex_TrimCompressionSuffix(t *testing.T) {
	// 64-char key + "01" = 66 chars ending in "01" should be trimmed to 64.
	withSuffix := testPrivateKeyHex + "01"
	cleaned := cleanPrivateKeyHex(withSuffix)
	if cleaned != testPrivateKeyHex {
		t.Fatalf("expected compression suffix trimmed, got %q (len %d)", cleaned, len(cleaned))
	}
}

func TestCleanPrivateKeyHex_BothPrefixAndSuffix(t *testing.T) {
	input := "0x" + testPrivateKeyHex + "01"
	cleaned := cleanPrivateKeyHex(input)
	if cleaned != testPrivateKeyHex {
		t.Fatalf("expected both prefix and suffix handled, got %q", cleaned)
	}
}

func TestCleanPrivateKeyHex_NoChange(t *testing.T) {
	cleaned := cleanPrivateKeyHex(testPrivateKeyHex)
	if cleaned != testPrivateKeyHex {
		t.Fatalf("expected no change, got %q", cleaned)
	}
}

func TestPrivateKeyToPublicKey_Length33(t *testing.T) {
	pubKey, err := PrivateKeyToPublicKey(testPrivateKeyHex)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pubKey) != 33 {
		t.Fatalf("expected 33-byte compressed public key, got %d bytes", len(pubKey))
	}
}

func TestPrivateKeyToPublicKey_CompressedPrefix(t *testing.T) {
	pubKey, err := PrivateKeyToPublicKey(testPrivateKeyHex)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pubKey[0] != 0x02 && pubKey[0] != 0x03 {
		t.Fatalf("expected compressed pubkey prefix 0x02 or 0x03, got 0x%02x", pubKey[0])
	}
}

func TestPrivateKeyToPublicKey_Deterministic(t *testing.T) {
	pub1, err := PrivateKeyToPublicKey(testPrivateKeyHex)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	pub2, err := PrivateKeyToPublicKey(testPrivateKeyHex)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Equal(pub1, pub2) {
		t.Fatalf("public key derivation is not deterministic")
	}
}

func TestPrivateKeyToPublicKey_With0xPrefix(t *testing.T) {
	pub1, err := PrivateKeyToPublicKey(testPrivateKeyHex)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	pub2, err := PrivateKeyToPublicKey("0x" + testPrivateKeyHex)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Equal(pub1, pub2) {
		t.Fatalf("0x prefix should not change result")
	}
}

func TestPrivateKeyToPublicKey_WithCompressionSuffix(t *testing.T) {
	pub1, err := PrivateKeyToPublicKey(testPrivateKeyHex)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	pub2, err := PrivateKeyToPublicKey(testPrivateKeyHex + "01")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Equal(pub1, pub2) {
		t.Fatalf("01 compression suffix should not change result")
	}
}

func TestPrivateKeyToPublicKey_InvalidHex(t *testing.T) {
	_, err := PrivateKeyToPublicKey("not-a-hex-key")
	if err == nil {
		t.Fatal("expected error for invalid hex key")
	}
}

func TestHash160_Length20(t *testing.T) {
	pubKey, err := PrivateKeyToPublicKey(testPrivateKeyHex)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	h := Hash160(pubKey)
	if len(h) != 20 {
		t.Fatalf("expected 20-byte hash160, got %d bytes", len(h))
	}
}

func TestHash160_Deterministic(t *testing.T) {
	data := []byte("test data")
	h1 := Hash160(data)
	h2 := Hash160(data)
	if !bytes.Equal(h1, h2) {
		t.Fatalf("hash160 is not deterministic")
	}
}

func TestGetAddressVersion_Mainnet(t *testing.T) {
	v := GetAddressVersion("mainnet")
	if v != 22 {
		t.Fatalf("expected mainnet version 22, got %d", v)
	}
}

func TestGetAddressVersion_Testnet(t *testing.T) {
	v := GetAddressVersion("testnet")
	if v != 26 {
		t.Fatalf("expected testnet version 26, got %d", v)
	}
}

func TestGetAddressVersion_DefaultIsTestnet(t *testing.T) {
	v := GetAddressVersion("anything-else")
	if v != 26 {
		t.Fatalf("expected non-mainnet to default to 26, got %d", v)
	}
}

func TestAddressVersionConstants(t *testing.T) {
	if AddressVersionMainnetSingleSig != 22 {
		t.Fatalf("expected AddressVersionMainnetSingleSig = 22, got %d", AddressVersionMainnetSingleSig)
	}
	if AddressVersionTestnetSingleSig != 26 {
		t.Fatalf("expected AddressVersionTestnetSingleSig = 26, got %d", AddressVersionTestnetSingleSig)
	}
}

func TestPublicKeyToAddress_TestnetPrefix(t *testing.T) {
	pubKey, err := PrivateKeyToPublicKey(testPrivateKeyHex)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	addr, err := PublicKeyToAddress(pubKey, "testnet")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(addr, "ST") {
		t.Fatalf("expected testnet address to start with 'ST', got %q", addr)
	}
}

func TestPublicKeyToAddress_MainnetPrefix(t *testing.T) {
	pubKey, err := PrivateKeyToPublicKey(testPrivateKeyHex)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	addr, err := PublicKeyToAddress(pubKey, "mainnet")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(addr, "SP") {
		t.Fatalf("expected mainnet address to start with 'SP', got %q", addr)
	}
}

func TestPrivateKeyToAddress_TestnetPrefix(t *testing.T) {
	addr, err := PrivateKeyToAddress(testPrivateKeyHex, "testnet")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(addr, "ST") {
		t.Fatalf("expected testnet address to start with 'ST', got %q", addr)
	}
}

func TestPrivateKeyToAddress_MainnetPrefix(t *testing.T) {
	addr, err := PrivateKeyToAddress(testPrivateKeyHex, "mainnet")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(addr, "SP") {
		t.Fatalf("expected mainnet address to start with 'SP', got %q", addr)
	}
}

func TestPrivateKeyToAddress_Deterministic(t *testing.T) {
	addr1, err := PrivateKeyToAddress(testPrivateKeyHex, "testnet")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	addr2, err := PrivateKeyToAddress(testPrivateKeyHex, "testnet")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if addr1 != addr2 {
		t.Fatalf("address derivation is not deterministic: %q vs %q", addr1, addr2)
	}
}

func TestPublicKeyToAddress_MatchesPrivateKeyToAddress(t *testing.T) {
	pubKey, err := PrivateKeyToPublicKey(testPrivateKeyHex)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, network := range []string{"mainnet", "testnet"} {
		addrFromPub, err := PublicKeyToAddress(pubKey, network)
		if err != nil {
			t.Fatalf("PublicKeyToAddress(%s): %v", network, err)
		}
		addrFromPriv, err := PrivateKeyToAddress(testPrivateKeyHex, network)
		if err != nil {
			t.Fatalf("PrivateKeyToAddress(%s): %v", network, err)
		}
		if addrFromPub != addrFromPriv {
			t.Fatalf("addresses don't match for %s: PublicKeyToAddress=%q, PrivateKeyToAddress=%q",
				network, addrFromPub, addrFromPriv)
		}
	}
}
