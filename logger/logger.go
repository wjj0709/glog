package logger

import (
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