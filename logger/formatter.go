package logger

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// CustomHandler 自定义日志处理器
type CustomHandler struct {
	handler slog.Handler
	writer  LogWriter
}

// NewCustomHandler 创建自定义处理器
func NewCustomHandler(writer LogWriter, level slog.Level) *CustomHandler {
	opts := &slog.HandlerOptions{
		Level: level,
	}
	
	return &CustomHandler{
		handler: slog.NewTextHandler(writer, opts),
		writer:  writer,
	}
}

// Enabled 检查日志级别是否启用
func (h *CustomHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.handler.Enabled(ctx, level)
}

// Handle 处理日志记录
func (h *CustomHandler) Handle(ctx context.Context, record slog.Record) error {
	// 获取调用者信息
	var pcs [1]uintptr
	runtime.Callers(5, pcs[:]) // 跳过runtime.Callers, Handle, slog内部调用
	frame, _ := runtime.CallersFrames(pcs[:]).Next()
	
	// 获取协程ID
	goroutineID := getGoroutineID()
	
	// 格式化时间
	timeStr := record.Time.Format("2006-01-02 15:04:05.000")
	
	// 获取文件名和行号
	filename := filepath.Base(frame.File)
	line := frame.Line
	
	// 格式化日志级别
	levelStr := formatLevel(record.Level)
	
	// 构建格式化的日志消息
	formattedMsg := fmt.Sprintf("%-23s %-5s [%-10s] [%-20s:%-4d] %s",
		timeStr,
		levelStr,
		fmt.Sprintf("G-%d", goroutineID),
		filename,
		line,
		record.Message,
	)
	
	// 添加属性
	if record.NumAttrs() > 0 {
		var attrs []string
		record.Attrs(func(attr slog.Attr) bool {
			attrs = append(attrs, fmt.Sprintf("%s=%v", attr.Key, attr.Value))
			return true
		})
		if len(attrs) > 0 {
			formattedMsg += " " + strings.Join(attrs, " ")
		}
	}
	
	formattedMsg += "\n"
	
	// 写入日志
	_, err := h.writer.Write([]byte(formattedMsg))
	return err
}

// WithAttrs 添加属性
func (h *CustomHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &CustomHandler{
		handler: h.handler.WithAttrs(attrs),
		writer:  h.writer,
	}
}

// WithGroup 添加组
func (h *CustomHandler) WithGroup(name string) slog.Handler {
	return &CustomHandler{
		handler: h.handler.WithGroup(name),
		writer:  h.writer,
	}
}

// formatLevel 格式化日志级别
func formatLevel(level slog.Level) string {
	switch level {
	case slog.LevelDebug:
		return "DEBUG"
	case slog.LevelInfo:
		return "INFO"
	case slog.LevelWarn:
		return "WARN"
	case slog.LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// getGoroutineID 获取协程ID
func getGoroutineID() int {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	idField := strings.Fields(strings.TrimPrefix(string(buf[:n]), "goroutine "))[0]
	id, _ := strconv.Atoi(idField)
	return id
}