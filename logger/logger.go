package logger

import (
	"fmt"
	"log/slog"
)

var logger *slog.Logger

func init() {
	// 文件 Handler（传入空字符串以使用配置文件中的设置）
	fileHandler := NewLevelFileHandler("")

	// 控制台 Handler（自定义格式，不使用key=value）
	consoleHandler := &ConsoleHandler{}

	// 创建多重处理器
	multiHandler := &MultiHandler{
		handlers: []slog.Handler{consoleHandler, fileHandler},
	}

	logger = slog.New(multiHandler)
}

func Debug(msg string, args ...any) {
	logger.Debug(msg, args...)
}

func Info(msg string, args ...any) {
	logger.Info(msg, args...)
}

func Warn(msg string, args ...any) {
	logger.Warn(msg, args...)
}

func Error(msg string, args ...any) {
	logger.Error(msg, args...)
}

// 格式化打印函数
func Debugf(format string, args ...any) {
	logger.Debug(fmt.Sprintf(format, args...))
}

func Infof(format string, args ...any) {
	logger.Info(fmt.Sprintf(format, args...))
}

func Warnf(format string, args ...any) {
	logger.Warn(fmt.Sprintf(format, args...))
}

func Errorf(format string, args ...any) {
	logger.Error(fmt.Sprintf(format, args...))
}
