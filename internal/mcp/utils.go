package mcp

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"math/rand"
)

// GenReqID 生成请求 ID
// 格式: {prefix}_{timestamp_ms}_{random_hex}
func GenReqID(prefix string) string {
	timestamp := time.Now().UnixMilli()
	random := generateRandomHex(8)
	return fmt.Sprintf("%s_%d_%s", prefix, timestamp, random)
}

// generateRandomHex 生成指定长度的随机十六进制字符串
func generateRandomHex(length int) string {
	byteLen := (length + 1) / 2
	bytes := make([]byte, byteLen)
	for i := range bytes {
		bytes[i] = byte(rand.Intn(256))
	}
	hex := hex.EncodeToString(bytes)
	if len(hex) > length {
		return hex[:length]
	}
	return hex
}

// Sign 计算请求签名
// 算法: sha256_hex(secret + bot_id + time + nonce)
func Sign(secret, botID string, time uint64, nonce string) string {
	input := fmt.Sprintf("%s%s%d%s", secret, botID, time, nonce)
	return sha256Hex(input)
}

// sha256Hex 计算 SHA-256 哈希并返回小写十六进制字符串
func sha256Hex(input string) string {
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:])
}
