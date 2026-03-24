package stackstx

import (
	"encoding/hex"
	"strings"
	"testing"
)

// ---------- STX Transfer tests ----------

func TestBuildSTXTransfer_ReturnsValidHex(t *testing.T) {
	txHex, err := BuildSTXTransfer(
		testPrivateKeyHex,
		"ST36ZR8E4S9N8DVFJHG1D1X2RAQWWKGH41XTA7ZT2",
		1000,
		"",
		0, 200,
		"testnet",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := hex.DecodeString(txHex); err != nil {
		t.Fatalf("expected valid hex string, got decode error: %v", err)
	}
}

func TestBuildSTXTransfer_TestnetVersion(t *testing.T) {
	txHex, err := BuildSTXTransfer(
		testPrivateKeyHex,
		"ST36ZR8E4S9N8DVFJHG1D1X2RAQWWKGH41XTA7ZT2",
		1000,
		"",
		0, 200,
		"testnet",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(txHex, "80") {
		t.Fatalf("expected testnet tx hex to start with '80', got prefix %q", txHex[:4])
	}
}

func TestBuildSTXTransfer_MainnetVersion(t *testing.T) {
	txHex, err := BuildSTXTransfer(
		testPrivateKeyHex,
		"SP36ZR8E4S9N8DVFJHG1D1X2RAQWWKGH41ZPXMTTX",
		1000,
		"",
		0, 200,
		"mainnet",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(txHex, "00") {
		t.Fatalf("expected mainnet tx hex to start with '00', got prefix %q", txHex[:4])
	}
}

func TestBuildSTXTransfer_WithMemo(t *testing.T) {
	txHex, err := BuildSTXTransfer(
		testPrivateKeyHex,
		"ST36ZR8E4S9N8DVFJHG1D1X2RAQWWKGH41XTA7ZT2",
		1000,
		"hello world",
		0, 200,
		"testnet",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := hex.DecodeString(txHex); err != nil {
		t.Fatalf("expected valid hex string with memo, got decode error: %v", err)
	}
}

func TestBuildSTXTransfer_Deterministic(t *testing.T) {
	args := []interface{}{
		testPrivateKeyHex,
		"ST36ZR8E4S9N8DVFJHG1D1X2RAQWWKGH41XTA7ZT2",
		uint64(1000),
		"test memo",
		uint64(5), uint64(200),
		"testnet",
	}

	tx1, err := BuildSTXTransfer(
		args[0].(string), args[1].(string), args[2].(uint64),
		args[3].(string), args[4].(uint64), args[5].(uint64), args[6].(string),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tx2, err := BuildSTXTransfer(
		args[0].(string), args[1].(string), args[2].(uint64),
		args[3].(string), args[4].(uint64), args[5].(uint64), args[6].(string),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tx1 != tx2 {
		t.Fatalf("expected deterministic output, but got different results:\n  tx1=%s\n  tx2=%s", tx1, tx2)
	}
}

// ---------- Contract Call tests ----------

func TestBuildContractCall_ReturnsValidHex(t *testing.T) {
	sender := "ST36ZR8E4S9N8DVFJHG1D1X2RAQWWKGH41XTA7ZT2"
	args := [][]byte{
		SerializeUint(1000),
		SerializeStandardPrincipal(sender),
		SerializeStandardPrincipal(sender),
		SerializeOptionalNone(),
	}

	txHex, err := BuildContractCall(
		testPrivateKeyHex,
		"ST1F7QA2MDF17S807EPA36TSS8AMEFY4KA9TVGWXT",
		"sbtc-token",
		"transfer",
		args,
		0, 200,
		"testnet",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := hex.DecodeString(txHex); err != nil {
		t.Fatalf("expected valid hex string, got decode error: %v", err)
	}
}

func TestBuildContractCall_TestnetVersion(t *testing.T) {
	sender := "ST36ZR8E4S9N8DVFJHG1D1X2RAQWWKGH41XTA7ZT2"
	args := [][]byte{
		SerializeUint(1000),
		SerializeStandardPrincipal(sender),
		SerializeStandardPrincipal(sender),
		SerializeOptionalNone(),
	}

	txHex, err := BuildContractCall(
		testPrivateKeyHex,
		"ST1F7QA2MDF17S807EPA36TSS8AMEFY4KA9TVGWXT",
		"sbtc-token",
		"transfer",
		args,
		0, 200,
		"testnet",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(txHex, "80") {
		t.Fatalf("expected testnet tx hex to start with '80', got prefix %q", txHex[:4])
	}
}
