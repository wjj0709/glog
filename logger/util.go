package logger

import (
	"runtime"
	"strings"
)

// LogContext 包含日志上下文信息
type LogContext struct {
	Filename    string
	Line        int
	GoroutineID string
}

// getLogContext 一次性获取所有日志上下文信息，减少函数调用次数
func getLogContext() LogContext {
	// 获取调用者信息
	filename, line := "unknown", 0
	for skip := 3; skip <= 15; skip++ {
		_, file, lineNum, ok := runtime.Caller(skip)
		if !ok {
			continue
		}
		// 只保留文件名，不要完整路径
		parts := strings.Split(file, "/")
		fname := parts[len(parts)-1]
		// 跳过Go运行时、slog内部文件和logger包文件
		if !strings.Contains(fname, "proc.go") &&
			!strings.Contains(fname, "asm_") &&
			!strings.Contains(file, "log/slog") &&
			!strings.Contains(file, "runtime/") &&
			!strings.Contains(file, "/logger/") &&
			fname != "logger.go" &&
			fname != "file_handler.go" &&
			fname != "console_handler.go" &&
			fname != "multi_handler.go" &&
			fname != "util.go" {
			filename = fname
			line = lineNum
			break
		}
	}

	// 获取协程ID
	buf := make([]byte, 64)
	buf = buf[:runtime.Stack(buf, false)]
	// 解析 "goroutine 1 [running]:" 格式
	s := string(buf)
	s = strings.TrimPrefix(s, "goroutine ")
	goroutineID := s[:strings.IndexByte(s, ' ')]

	return LogContext{
		Filename:    filename,
		Line:        line,
		GoroutineID: goroutineID,
	}
}
