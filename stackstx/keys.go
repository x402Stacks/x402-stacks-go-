package stackstx

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"golang.org/x/crypto/ripemd160"
)

// Address version constants for Stacks single-sig addresses.
const (
	AddressVersionMainnetSingleSig byte = 22
	AddressVersionTestnetSingleSig byte = 26
)

// cleanPrivateKeyHex strips a leading "0x" prefix and, if the result is
// 66 hex characters ending in "01" (compressed-key indicator), trims
// those last two characters to yield the raw 32-byte (64-char) key.
func cleanPrivateKeyHex(keyHex string) string {
	keyHex = strings.TrimPrefix(keyHex, "0x")
	if len(keyHex) == 66 && strings.HasSuffix(keyHex, "01") {
		keyHex = keyHex[:64]
	}
	return keyHex
}

// PrivateKeyToPublicKey derives a compressed secp256k1 public key (33 bytes)
// from the given private key hex string.
func PrivateKeyToPublicKey(privateKeyHex string) ([]byte, error) {
	cleaned := cleanPrivateKeyHex(privateKeyHex)
	keyBytes, err := hex.DecodeString(cleaned)
	if err != nil {
		return nil, errors.New("keys: invalid private key hex: " + err.Error())
	}
	if len(keyBytes) != 32 {
		return nil, errors.New("keys: private key must be 32 bytes")
	}

	privKey := secp256k1.PrivKeyFromBytes(keyBytes)
	pubKey := privKey.PubKey()
	return pubKey.SerializeCompressed(), nil
}

// Hash160 computes RIPEMD160(SHA256(data)).
func Hash160(data []byte) []byte {
	sha := sha256.Sum256(data)
	ripe := ripemd160.New()
	ripe.Write(sha[:])
	return ripe.Sum(nil)
}

// GetAddressVersion returns the Stacks address version byte for the
// given network name. "mainnet" returns 22; everything else returns 26.
func GetAddressVersion(network string) byte {
	if network == "mainnet" {
		return AddressVersionMainnetSingleSig
	}
	return AddressVersionTestnetSingleSig
}

// PublicKeyToAddress converts a compressed public key to a Stacks address
// for the given network. It computes hash160(pubKey) and encodes it with
// the C32Address format defined in c32.go.
func PublicKeyToAddress(pubKey []byte, network string) (string, error) {
	if len(pubKey) != 33 {
		return "", errors.New("keys: public key must be 33 bytes (compressed)")
	}
	hash := Hash160(pubKey)
	version := GetAddressVersion(network)
	return C32Address(version, hash), nil
}

// PrivateKeyToAddress derives the Stacks address for a private key on
// the given network. It is a convenience wrapper around PrivateKeyToPublicKey
// and PublicKeyToAddress.
func PrivateKeyToAddress(privateKeyHex string, network string) (string, error) {
	pubKey, err := PrivateKeyToPublicKey(privateKeyHex)
	if err != nil {
		return "", err
	}
	return PublicKeyToAddress(pubKey, network)
}
