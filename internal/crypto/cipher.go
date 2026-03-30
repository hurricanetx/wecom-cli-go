package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
)

const (
	// NonceSize AES-GCM nonce 大小 (96 bits)
	NonceSize = 12
	// TagSize AES-GCM 认证标签大小 (128 bits)
	TagSize = 16
	// KeySize AES-256 密钥大小 (256 bits)
	KeySize = 32
)

var (
	// ErrDecryptFailed 解密失败
	ErrDecryptFailed = errors.New("数据解密失败")
	// ErrInvalidData 数据格式无效
	ErrInvalidData = errors.New("数据格式无效")
)

// Encrypt 使用 AES-256-GCM 加密数据
// 返回格式: nonce (12 bytes) || ciphertext || tag (16 bytes)
func Encrypt(key []byte, plaintext []byte) ([]byte, error) {
	if len(key) != KeySize {
		return nil, errors.New("invalid key size")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, NonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// Decrypt 解密 AES-256-GCM 加密的数据
// 预期格式: nonce (12 bytes) || ciphertext || tag (16 bytes)
func Decrypt(key []byte, data []byte) ([]byte, error) {
	if len(key) != KeySize {
		return nil, errors.New("invalid key size")
	}

	if len(data) < NonceSize+TagSize {
		return nil, ErrInvalidData
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := data[:NonceSize]
	ciphertext := data[NonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrDecryptFailed
	}

	return plaintext, nil
}
