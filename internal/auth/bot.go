package auth

import (
	"time"
)

// Bot 企业微信机器人信息
type Bot struct {
	ID         string `json:"id"`          // Bot ID
	Secret     string `json:"secret"`      // Bot Secret
	CreateTime uint64 `json:"create_time"` // 创建时间戳 (Unix 秒)
}

// NewBot 创建新的 Bot 实例
func NewBot(id, secret string) *Bot {
	return &Bot{
		ID:         id,
		Secret:     secret,
		CreateTime: uint64(time.Now().Unix()),
	}
}
