package crypto

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/99designs/keyring"
	"github.com/wecom/cli/internal/constants"
)

const (
	// KeyringService 密钥库服务名
	KeyringService = "wecom-cli"
	// KeyringUser 密钥库用户名
	KeyringUser = "encryption-key"
	// KeyFileName 密钥文件回退名称
	KeyFileName = ".encryption_key"
)

var (
	// ErrKeyNotFound 密钥未找到
	ErrKeyNotFound = errors.New("encryption key not found")
)

// GenerateRandomKey 生成随机 256-bit 密钥
func GenerateRandomKey() []byte {
	key := make([]byte, KeySize)
	rand.Read(key)
	return key
}

// encodeKey 将密钥编码为 Base64 字符串
func encodeKey(key []byte) string {
	return base64.StdEncoding.EncodeToString(key)
}

// decodeKey 将 Base64 字符串解码为密钥
func decodeKey(s string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	if len(key) != KeySize {
		return nil, errors.New("invalid key length")
	}
	return key, nil
}

// getKeyring 获取密钥库实例
func getKeyring() (keyring.Keyring, error) {
	return keyring.Open(keyring.Config{
		ServiceName: KeyringService,
	})
}

// LoadKeyFromKeyring 从密钥库加载密钥
func LoadKeyFromKeyring() ([]byte, error) {
	ring, err := getKeyring()
	if err != nil {
		return nil, err
	}

	item, err := ring.Get(KeyringUser)
	if err != nil {
		return nil, err
	}

	return decodeKey(string(item.Data))
}

// LoadKeyFromFile 从文件加载密钥
func LoadKeyFromFile() ([]byte, error) {
	keyPath := filepath.Join(constants.ConfigDir(), KeyFileName)
	data, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}
	return decodeKey(string(data))
}

// LoadExistingKey 加载已有密钥
// 优先级: 文件 -> keyring
func LoadExistingKey() ([]byte, error) {
	// 先尝试从文件加载
	if key, err := LoadKeyFromFile(); err == nil {
		return key, nil
	}
	// 再尝试从 keyring 加载
	if key, err := LoadKeyFromKeyring(); err == nil {
		return key, nil
	}
	return nil, ErrKeyNotFound
}

// SaveKey 保存密钥
// 同时写入文件和 keyring
func SaveKey(key []byte) error {
	b64 := encodeKey(key)

	// 写入文件回退
	configDir := constants.ConfigDir()
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return err
	}

	keyPath := filepath.Join(configDir, KeyFileName)
	if err := os.WriteFile(keyPath, []byte(b64), 0600); err != nil {
		return err
	}

	// 尝试写入 keyring
	ring, err := getKeyring()
	if err == nil {
		ring.Set(keyring.Item{
			Key:  KeyringUser,
			Data: []byte(b64),
		})
	}

	return nil
}

// EncryptData 加密可序列化数据
func EncryptData(data interface{}, key []byte) ([]byte, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return Encrypt(key, jsonData)
}

// DecryptData 解密数据到指定类型
func DecryptData(data []byte, key []byte, out interface{}) error {
	plaintext, err := Decrypt(key, data)
	if err != nil {
		return err
	}
	return json.Unmarshal(plaintext, out)
}

// TryDecryptData 尝试解密，自动查找密钥
func TryDecryptData(data []byte, out interface{}) error {
	key, err := LoadExistingKey()
	if err != nil {
		return err
	}
	return DecryptData(data, key, out)
}
