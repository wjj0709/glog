package logger

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"glog/config"
)

// Logger 日志管理器
type Logger struct {
	debugLogger *slog.Logger
	infoLogger  *slog.Logger
	warnLogger  *slog.Logger
	errorLogger *slog.Logger
	allLogger   *slog.Logger
	writers     []LogWriter
}

var globalLogger *Logger

// Init 初始化日志系统
func Init() error {
	cfg := config.GlobalConfig
	if cfg == nil {
		return fmt.Errorf("配置未加载")
	}

	// 确保日志目录存在
	if err := os.MkdirAll(cfg.Log.Dir, 0755); err != nil {
		return fmt.Errorf("创建日志目录失败: %w", err)
	}

	// 创建各级别日志文件写入器
	debugWriter, err := NewFileWriter(filepath.Join(cfg.Log.Dir, "debug.log"), cfg.Log.MaxSize)
	if err != nil {
		return fmt.Errorf("创建DEBUG日志写入器失败: %w", err)
	}

	infoWriter, err := NewFileWriter(filepath.Join(cfg.Log.Dir, "info.log"), cfg.Log.MaxSize)
	if err != nil {
		return fmt.Errorf("创建INFO日志写入器失败: %w", err)
	}

	warnWriter, err := NewFileWriter(filepath.Join(cfg.Log.Dir, "warn.log"), cfg.Log.MaxSize)
	if err != nil {
		return fmt.Errorf("创建WARN日志写入器失败: %w", err)
	}

	errorWriter, err := NewFileWriter(filepath.Join(cfg.Log.Dir, "error.log"), cfg.Log.MaxSize)
	if err != nil {
		return fmt.Errorf("创建ERROR日志写入器失败: %w", err)
	}

	allWriter, err := NewFileWriter(filepath.Join(cfg.Log.Dir, "all.log"), cfg.Log.MaxSize)
	if err != nil {
		return fmt.Errorf("创建ALL日志写入器失败: %w", err)
	}

	// 创建控制台写入器
	consoleWriter := NewConsoleWriter()

	// 创建多重写入器（文件+控制台）
	debugMultiWriter := NewMultiWriter(debugWriter, allWriter, consoleWriter)
	infoMultiWriter := NewMultiWriter(infoWriter, allWriter, consoleWriter)
	warnMultiWriter := NewMultiWriter(warnWriter, allWriter, consoleWriter)
	errorMultiWriter := NewMultiWriter(errorWriter, allWriter, consoleWriter)
	allMultiWriter := NewMultiWriter(allWriter, consoleWriter)

	// 解析日志级别
	// level := parseLevel(cfg.Log.Level)

	// 创建各级别日志器
	globalLogger = &Logger{
		debugLogger: slog.New(NewCustomHandler(debugMultiWriter, slog.LevelDebug)),
		infoLogger:  slog.New(NewCustomHandler(infoMultiWriter, slog.LevelInfo)),
		warnLogger:  slog.New(NewCustomHandler(warnMultiWriter, slog.LevelWarn)),
		errorLogger: slog.New(NewCustomHandler(errorMultiWriter, slog.LevelError)),
		allLogger:   slog.New(NewCustomHandler(allMultiWriter, slog.LevelDebug)), // 记录所有级别，从DEBUG开始
		writers: []LogWriter{
			debugWriter, infoWriter, warnWriter, errorWriter, allWriter,
			debugMultiWriter, infoMultiWriter, warnMultiWriter, errorMultiWriter, allMultiWriter,
		},
	}

	// 启动日志清理任务
	go startLogCleanup()

	return nil
}

// Debug 记录DEBUG级别日志
func Debug(msg string, args ...any) {
	if globalLogger != nil {
		globalLogger.debugLogger.Debug(msg, args...)
	}
}

// Info 记录INFO级别日志
func Info(msg string, args ...any) {
	if globalLogger != nil {
		globalLogger.infoLogger.Info(msg, args...)
	}
}

// Warn 记录WARN级别日志
func Warn(msg string, args ...any) {
	if globalLogger != nil {
		globalLogger.warnLogger.Warn(msg, args...)
	}
}

// Error 记录ERROR级别日志
func Error(msg string, args ...any) {
	if globalLogger != nil {
		globalLogger.errorLogger.Error(msg, args...)
	}
}

// Debugf 记录格式化的DEBUG级别日志
func Debugf(format string, args ...any) {
	if globalLogger != nil {
		globalLogger.debugLogger.Debug(fmt.Sprintf(format, args...))
	}
}

// Infof 记录格式化的INFO级别日志
func Infof(format string, args ...any) {
	if globalLogger != nil {
		globalLogger.infoLogger.Info(fmt.Sprintf(format, args...))
	}
}

// Warnf 记录格式化的WARN级别日志
func Warnf(format string, args ...any) {
	if globalLogger != nil {
		globalLogger.warnLogger.Warn(fmt.Sprintf(format, args...))
	}
}

// Errorf 记录格式化的ERROR级别日志
func Errorf(format string, args ...any) {
	if globalLogger != nil {
		globalLogger.errorLogger.Error(fmt.Sprintf(format, args...))
	}
}

// Debugln 记录DEBUG级别日志（自动换行）
func Debugln(args ...any) {
	if globalLogger != nil {
		globalLogger.debugLogger.Debug(fmt.Sprintln(args...))
	}
}

// Infoln 记录INFO级别日志（自动换行）
func Infoln(args ...any) {
	if globalLogger != nil {
		globalLogger.infoLogger.Info(fmt.Sprintln(args...))
	}
}

// Warnln 记录WARN级别日志（自动换行）
func Warnln(args ...any) {
	if globalLogger != nil {
		globalLogger.warnLogger.Warn(fmt.Sprintln(args...))
	}
}

// Errorln 记录ERROR级别日志（自动换行）
func Errorln(args ...any) {
	if globalLogger != nil {
		globalLogger.errorLogger.Error(fmt.Sprintln(args...))
	}
}

// Close 关闭日志系统
func Close() error {
	if globalLogger != nil {
		for _, writer := range globalLogger.writers {
			if err := writer.Close(); err != nil {
				return err
			}
		}
	}
	return nil
}

// startLogCleanup 启动日志清理任务
func startLogCleanup() {
	ticker := time.NewTicker(24 * time.Hour) // 每天检查一次
	defer ticker.Stop()

	for range ticker.C {
		cleanupOldLogs()
	}
}

// cleanupOldLogs 清理过期日志文件
func cleanupOldLogs() {
	cfg := config.GlobalConfig
	if cfg == nil {
		return
	}

	cutoff := time.Now().AddDate(0, 0, -cfg.Log.MaxDays)

	err := filepath.Walk(cfg.Log.Dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 只处理备份日志文件（包含时间戳的文件）
		if !info.IsDir() && strings.Contains(info.Name(), ".log.") {
			if info.ModTime().Before(cutoff) {
				if err := os.Remove(path); err != nil {
					fmt.Printf("删除过期日志文件失败: %s, 错误: %v\n", path, err)
				} else {
					fmt.Printf("删除过期日志文件: %s\n", path)
				}
			}
		}
		return nil
	})

	if err != nil {
		fmt.Printf("清理日志文件时出错: %v\n", err)
	}
}
