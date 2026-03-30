package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wecom/cli/internal/constants"
)

var (
	// logLevel 当前日志级别
	logLevel = 0 // 0: off, 1: error, 2: warn, 3: info, 4: debug
	// logFile 日志文件
	logFile *os.File
)

const (
	LevelOff   = 0
	LevelError = 1
	LevelWarn  = 2
	LevelInfo  = 3
	LevelDebug = 4
)

// InitLogging 初始化日志系统
func InitLogging() {
	// 解析日志级别
	levelStr := os.Getenv(constants.EnvLogLevel)
	switch levelStr {
	case "error":
		logLevel = LevelError
	case "warn", "warning":
		logLevel = LevelWarn
	case "info":
		logLevel = LevelInfo
	case "debug":
		logLevel = LevelDebug
	default:
		logLevel = LevelOff
	}

	// 设置日志文件
	if logDir := os.Getenv(constants.EnvLogFile); logDir != "" {
		logPath := filepath.Join(logDir, "wecom-cli.log")
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err == nil {
			logFile = f
		}
	}
}

// Close 关闭日志文件
func Close() {
	if logFile != nil {
		logFile.Close()
	}
}

// log 写入日志
func log(level int, prefix, format string, args ...interface{}) {
	if logLevel < level {
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	msg := fmt.Sprintf(format, args...)
	line := fmt.Sprintf("[%s] %s: %s\n", timestamp, prefix, msg)

	if logFile != nil {
		logFile.WriteString(line)
	}
}

// Debug 调试日志
func Debug(format string, args ...interface{}) {
	log(LevelDebug, "DEBUG", format, args...)
}

// Info 信息日志
func Info(format string, args ...interface{}) {
	log(LevelInfo, "INFO", format, args...)
}

// Warn 警告日志
func Warn(format string, args ...interface{}) {
	log(LevelWarn, "WARN", format, args...)
}

// Error 错误日志
func Error(format string, args ...interface{}) {
	log(LevelError, "ERROR", format, args...)
}
