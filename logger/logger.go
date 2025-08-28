package logger

import (
	"fmt"
	"log/slog"
)

var log *slog.Logger

func init() {
	// 控制台 Handler（自定义格式）
	consoleHandler := &ConsoleHandler{}

	log = slog.New(consoleHandler)
}

func Debug(msg string, args ...any) {
	log.Debug(msg, args...)
}

func Info(msg string, args ...any) {
	log.Info(msg, args...)
}

func Warn(msg string, args ...any) {
	log.Warn(msg, args...)
}

func Error(msg string, args ...any) {
	log.Error(msg, args...)
}

// 格式化打印函数
func Debugf(format string, args ...any) {
	log.Debug(fmt.Sprintf(format, args...))
}

func Infof(format string, args ...any) {
	log.Info(fmt.Sprintf(format, args...))
}

func Warnf(format string, args ...any) {
	log.Warn(fmt.Sprintf(format, args...))
}

func Errorf(format string, args ...any) {
	log.Error(fmt.Sprintf(format, args...))
}