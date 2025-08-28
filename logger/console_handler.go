package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// ConsoleHandler 自定义控制台处理器，不使用key=value格式
type ConsoleHandler struct{}

func (c *ConsoleHandler) Handle(ctx context.Context, r slog.Record) error {
	// 获取调用信息
	logCtx := getLogContext()

	// 提取属性值（不使用key=value格式）
	var values []string
	r.Attrs(func(a slog.Attr) bool {
		values = append(values, fmt.Sprintf("%v", a.Value.Any()))
		return true
	})

	// 构建完整消息
	message := r.Message
	if len(values) > 0 {
		message = fmt.Sprintf("%s %s", message, strings.Join(values, " "))
	}

	// 格式化为对齐的列: 时间(毫秒) [级别] [协程ID] [文件:行号] 消息
	logLine := fmt.Sprintf(
		"%-23s [%-5s] [goroutine-%-3s] [%-15s:%-4d] %s\n", // 日志格式
		r.Time.Format("2006-01-02 15:04:05.000"), // 时间格式化
		r.Level.String(), // 日志级别
		logCtx.GoroutineID, // 协程
		logCtx.Filename, // 文件名
		logCtx.Line, // 行号
		message, // 日志消息
	)
	_, err := os.Stdout.WriteString(logLine)
	return err
}

func (c *ConsoleHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return true
}

func (c *ConsoleHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return c
}

func (c *ConsoleHandler) WithGroup(name string) slog.Handler {
	return c
}
