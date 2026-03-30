package auth

import (
	"os"
	"path/filepath"

	"github.com/wecom/cli/internal/constants"
	"github.com/wecom/cli/internal/crypto"
	"github.com/wecom/cli/internal/fsutil"
)

const botInfoFile = "bot.enc"

// GetBotInfo 从磁盘读取加密的 Bot 信息
func GetBotInfo() (*Bot, error) {
	path := filepath.Join(constants.ConfigDir(), botInfoFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var bot Bot
	if err := crypto.TryDecryptData(data, &bot); err != nil {
		return nil, err
	}
	return &bot, nil
}

// SetBotInfo 加密并持久化 Bot 信息
func SetBotInfo(bot *Bot) error {
	// 1. 加载或生成加密密钥
	key, err := crypto.LoadExistingKey()
	if err != nil {
		key = crypto.GenerateRandomKey()
	}

	// 2. 保存密钥
	if err := crypto.SaveKey(key); err != nil {
		return err
	}

	// 3. 加密 Bot 信息
	encrypted, err := crypto.EncryptData(bot, key)
	if err != nil {
		return err
	}

	// 4. 写入文件
	path := filepath.Join(constants.ConfigDir(), botInfoFile)
	return fsutil.AtomicWrite(path, encrypted, 0600)
}

// ClearBotInfo 清除存储的 Bot 信息
func ClearBotInfo() {
	path := filepath.Join(constants.ConfigDir(), botInfoFile)
	os.Remove(path)
}
