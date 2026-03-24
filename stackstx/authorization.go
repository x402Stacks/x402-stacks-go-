package stackstx

import (
	"crypto/sha512"
	"encoding/binary"
	"encoding/hex"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
)

// SIP-005 transaction signing constants.
const (
	AuthTypeStandard           = 0x04
	SingleSigSpendingCondition = 0x00 // P2PKH
	SignatureLength            = 65
	TxVersionMainnet           = 0x00
	TxVersionTestnet           = 0x80
	ChainIDMainnet             = 0x00000001
	ChainIDTestnet             = 0x80000000
	AnchorModeAny              = 0x03
	PostConditionModeAllow     = 0x02
)

// sha512_256 computes the SHA-512/256 hash of data.
func sha512_256(data []byte) []byte {
	h := sha512.New512_256()
	h.Write(data)
	return h.Sum(nil)
}

// serializeSpendingCondition serializes a single-sig spending condition.
// Format: hash_mode(1) + signer(20) + nonce(8 BE) + fee(8 BE) +
// key_encoding(1) + signature(65) = 103 bytes.
func serializeSpendingCondition(hashMode byte, signer []byte, nonce, fee uint64, keyEncoding byte, signature []byte) []byte {
	buf := make([]byte, 103)
	buf[0] = hashMode
	copy(buf[1:21], signer)
	binary.BigEndian.PutUint64(buf[21:29], nonce)
	binary.BigEndian.PutUint64(buf[29:37], fee)
	buf[37] = keyEncoding
	copy(buf[38:103], signature)
	return buf
}

// serializeAuthorization serializes an authorization header.
// Format: auth_type(1) + spending condition.
func serializeAuthorization(authType byte, hashMode byte, signer []byte, nonce, fee uint64, keyEncoding byte, signature []byte) []byte {
	sc := serializeSpendingCondition(hashMode, signer, nonce, fee, keyEncoding, signature)
	buf := make([]byte, 1+len(sc))
	buf[0] = authType
	copy(buf[1:], sc)
	return buf
}

// serializeUnsignedTx serializes a full transaction.
// Format: version(1) + chain_id(4 BE) + authorization + anchor_mode(1) +
// post_condition_mode(1) + post_conditions + payload.
func serializeUnsignedTx(version byte, chainID uint32, auth []byte, anchorMode byte, postConditionMode byte, postConditions []byte, payload []byte) []byte {
	size := 1 + 4 + len(auth) + 1 + 1 + len(postConditions) + len(payload)
	buf := make([]byte, 0, size)

	buf = append(buf, version)

	chainIDBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(chainIDBytes, chainID)
	buf = append(buf, chainIDBytes...)

	buf = append(buf, auth...)
	buf = append(buf, anchorMode)
	buf = append(buf, postConditionMode)
	buf = append(buf, postConditions...)
	buf = append(buf, payload...)

	return buf
}

// computePresignSighash computes the two-step presign sighash for transaction signing.
//
// Step 1: Serialize the unsigned tx with CLEARED auth (nonce=0, fee=0,
// empty 65-byte signature) and compute SHA-512/256 to get the initial sighash.
//
// Step 2: Compute SHA-512/256(sighash + auth_type(1) + actual_fee(8 BE) +
// actual_nonce(8 BE)) to get the presign sighash.
func computePresignSighash(version byte, chainID uint32, authType byte, signer []byte, anchorMode byte, postConditionMode byte, postConditions []byte, payload []byte, actualFee, actualNonce uint64) []byte {
	// Step 1: build unsigned tx with cleared auth fields.
	emptySig := make([]byte, SignatureLength)
	auth := serializeAuthorization(authType, SingleSigSpendingCondition, signer, 0, 0, 0x00, emptySig)
	unsignedTx := serializeUnsignedTx(version, chainID, auth, anchorMode, postConditionMode, postConditions, payload)
	initialSighash := sha512_256(unsignedTx)

	// Step 2: hash(sighash + auth_type + fee + nonce).
	buf := make([]byte, 32+1+8+8)
	copy(buf[0:32], initialSighash)
	buf[32] = authType
	binary.BigEndian.PutUint64(buf[33:41], actualFee)
	binary.BigEndian.PutUint64(buf[41:49], actualNonce)

	return sha512_256(buf)
}

// signRecoverable signs a 32-byte message hash with the given private key
// and returns a 65-byte VRS recoverable signature.
//
// ecdsa.SignCompact returns [v(1), r(32), s(32)] where v is 27 or 28.
// We need VRS where v = sig[0] - 27. Result: v(1) + r(32) + s(32) = 65 bytes.
func signRecoverable(privateKeyHex string, messageHash []byte) ([]byte, error) {
	cleaned := cleanPrivateKeyHex(privateKeyHex)
	keyBytes, err := hex.DecodeString(cleaned)
	if err != nil {
		return nil, err
	}

	privKey := secp256k1.PrivKeyFromBytes(keyBytes)

	// SignCompact returns [v, r(32), s(32)] — 65 bytes total.
	compactSig := ecdsa.SignCompact(privKey, messageHash, false)

	// compactSig[0] is the recovery flag (27 or 28). Adjust to 0 or 1.
	result := make([]byte, SignatureLength)
	result[0] = compactSig[0] - 27
	copy(result[1:], compactSig[1:])

	return result, nil
}

// SignTransaction signs a Stacks transaction and returns the fully serialized
// signed transaction bytes.
//
//  1. Derive the public key hash (signer): PrivateKeyToPublicKey -> Hash160
//  2. Compute the presign sighash with cleared auth (nonce=0, fee=0),
//     then incorporate the actual fee and nonce in step 2
//  3. Sign the presign sighash with signRecoverable
//  4. Build the final signed tx with the real signature
func SignTransaction(privateKeyHex string, version byte, chainID uint32, nonce, fee uint64, anchorMode byte, postConditionMode byte, postConditions []byte, payload []byte) ([]byte, error) {
	// 1. Derive signer hash.
	pubKey, err := PrivateKeyToPublicKey(privateKeyHex)
	if err != nil {
		return nil, err
	}
	signer := Hash160(pubKey)

	// 2. Compute presign sighash.
	presignHash := computePresignSighash(version, chainID, AuthTypeStandard, signer, anchorMode, postConditionMode, postConditions, payload, fee, nonce)

	// 3. Sign.
	signature, err := signRecoverable(privateKeyHex, presignHash)
	if err != nil {
		return nil, err
	}

	// 4. Build final signed transaction.
	// key_encoding 0x00 = compressed
	auth := serializeAuthorization(AuthTypeStandard, SingleSigSpendingCondition, signer, nonce, fee, 0x00, signature)
	signedTx := serializeUnsignedTx(version, chainID, auth, anchorMode, postConditionMode, postConditions, payload)

	return signedTx, nil
}

// GetTxParams returns the transaction version byte and chain ID for the given
// network name. "mainnet" returns (0x00, 0x00000001); anything else returns
// (0x80, 0x80000000).
func GetTxParams(network string) (byte, uint32) {
	if network == "mainnet" {
		return TxVersionMainnet, ChainIDMainnet
	}
	return TxVersionTestnet, ChainIDTestnet
}

// EmptyPostConditions returns a serialized empty post-conditions list:
// 4 zero bytes representing a list of length 0.
func EmptyPostConditions() []byte {
	return make([]byte, 4)
}
