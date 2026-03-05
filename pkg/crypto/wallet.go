package crypto

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// GenerateNonce 生成随机 nonce（32字节十六进制）
func GenerateNonce() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// LoginChallengeMessage 生成让用户签名的消息
func LoginChallengeMessage(walletAddress, nonce string) string {
	return fmt.Sprintf(
		"Welcome to EventContract!\n\nPlease sign this message to verify your wallet ownership.\n\nWallet: %s\nNonce: %s\n\nThis request will not trigger a blockchain transaction or cost any gas fees.",
		strings.ToLower(walletAddress),
		nonce,
	)
}

// VerifySignature 验证以太坊钱包签名，返回签名者地址
// signature 为 0x 前缀的 hex 字符串（65 字节: r+s+v）
func VerifySignature(message, signature, walletAddress string) error {
	// 解码签名
	sig, err := hex.DecodeString(strings.TrimPrefix(signature, "0x"))
	if err != nil {
		return fmt.Errorf("invalid signature hex: %w", err)
	}
	if len(sig) != 65 {
		return fmt.Errorf("invalid signature length: %d", len(sig))
	}

	// 以太坊签名的 v 值为 27/28，需要转成 0/1
	if sig[64] >= 27 {
		sig[64] -= 27
	}

	// 计算带有以太坊前缀的消息哈希
	msgHash := signHash([]byte(message))

	// 从签名恢复公钥
	pubKey, err := crypto.Ecrecover(msgHash, sig)
	if err != nil {
		return fmt.Errorf("failed to recover public key: %w", err)
	}

	// 公钥 → 地址
	pubKeyECDSA, err := crypto.UnmarshalPubkey(pubKey)
	if err != nil {
		return fmt.Errorf("failed to unmarshal public key: %w", err)
	}
	recoveredAddr := crypto.PubkeyToAddress(*pubKeyECDSA)

	expected := common.HexToAddress(walletAddress)
	if recoveredAddr != expected {
		return fmt.Errorf("signature mismatch: expected %s, got %s", expected.Hex(), recoveredAddr.Hex())
	}
	return nil
}

// signHash 计算以太坊个人签名哈希
// "\x19Ethereum Signed Message:\n" + len(msg) + msg
func signHash(data []byte) []byte {
	msg := fmt.Sprintf("\x19Ethereum Signed Message:\n%d%s", len(data), data)
	return crypto.Keccak256([]byte(msg))
}
