package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

// getLogDirectoryFromConfig 从配置文件读取日志目录
func getLogDirectoryFromConfig() string {
	// 创建新的 viper 实例以避免缓存问题
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.SetDefault("log.directory", "logs")

	// 尝试读取配置文件
	if err := v.ReadInConfig(); err != nil {
		// 如果读取失败，返回默认值
		return "logs"
	}

	// 返回配置的日志目录
	return v.GetString("log.directory")
}

// LevelFileHandler 根据日志级别写入不同文件，同时所有日志也写入统一文件，历史日志按日期归档
type LevelFileHandler struct {
	baseLogDir  string
	currentDate string
	appFile     *os.File // 统一日志文件
	infoFile    *os.File
	debugFile   *os.File
	warnFile    *os.File
	errorFile   *os.File
}

func NewLevelFileHandler(logDir string) *LevelFileHandler {
	// 创建日志目录（如果不存在）
	if logDir == "" {
		// 从配置文件读取日志目录，如果配置不存在则使用默认值
		logDir = getLogDirectoryFromConfig()
	}

	if err := os.MkdirAll(logDir, 0755); err != nil {
		panic(err)
	}

	handler := &LevelFileHandler{
		baseLogDir:  logDir,
		currentDate: time.Now().Format("2006-01-02"),
	}

	// 初始化当前日志文件
	handler.initCurrentLogFiles()

	return handler
}

// initCurrentLogFiles 初始化当前日志文件
func (h *LevelFileHandler) initCurrentLogFiles() {
	// 创建当前日志文件路径（直接在logs目录下）
	appPath := filepath.Join(h.baseLogDir, "app.log")
	infoPath := filepath.Join(h.baseLogDir, "info.log")
	debugPath := filepath.Join(h.baseLogDir, "debug.log")
	warnPath := filepath.Join(h.baseLogDir, "warn.log")
	errorPath := filepath.Join(h.baseLogDir, "error.log")

	var err error
	h.appFile, err = os.OpenFile(appPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}

	h.infoFile, err = os.OpenFile(infoPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}

	h.debugFile, err = os.OpenFile(debugPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}

	h.warnFile, err = os.OpenFile(warnPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}

	h.errorFile, err = os.OpenFile(errorPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}
}

// archiveHistoryLogs 归档历史日志到日期目录
func (h *LevelFileHandler) archiveHistoryLogs() {
	today := time.Now().Format("2006-01-02")

	// 如果日期没有变化，不需要归档
	if h.currentDate == today {
		return
	}

	// 关闭当前文件
	h.closeFiles()

	// 创建历史日志目录
	historyDir := filepath.Join(h.baseLogDir, h.currentDate)
	if err := os.MkdirAll(historyDir, 0755); err != nil {
		// 如果创建目录失败，记录错误但继续执行
		fmt.Printf("Failed to create history directory %s: %v\n", historyDir, err)
	} else {
		// 移动历史日志文件到日期目录
		h.moveLogFile("app.log", historyDir)
		h.moveLogFile("info.log", historyDir)
		h.moveLogFile("debug.log", historyDir)
		h.moveLogFile("warn.log", historyDir)
		h.moveLogFile("error.log", historyDir)
	}

	// 清理超过30天的历史日志
	h.cleanupOldLogs()

	// 更新当前日期
	h.currentDate = today

	// 重新初始化当前日志文件
	h.initCurrentLogFiles()
}

// moveLogFile 移动日志文件到历史目录
func (h *LevelFileHandler) moveLogFile(filename, historyDir string) {
	srcPath := filepath.Join(h.baseLogDir, filename)
	dstPath := filepath.Join(historyDir, filename)

	// 检查源文件是否存在
	if _, err := os.Stat(srcPath); os.IsNotExist(err) {
		return // 文件不存在，跳过
	}

	// 移动文件
	if err := os.Rename(srcPath, dstPath); err != nil {
		fmt.Printf("Failed to move log file %s to %s: %v\n", srcPath, dstPath, err)
	}
}

// cleanupOldLogs 清理超过30天的历史日志目录
func (h *LevelFileHandler) cleanupOldLogs() {
	// 计算30天前的日期
	cutoffDate := time.Now().AddDate(0, 0, -30)

	// 读取日志目录下的所有子目录
	entries, err := os.ReadDir(h.baseLogDir)
	if err != nil {
		fmt.Printf("Failed to read log directory %s: %v\n", h.baseLogDir, err)
		return
	}

	for _, entry := range entries {
		// 跳过文件，只处理目录
		if !entry.IsDir() {
			continue
		}

		// 尝试解析目录名为日期
		dirName := entry.Name()
		dirDate, err := time.Parse("2006-01-02", dirName)
		if err != nil {
			// 如果不是日期格式的目录名，跳过
			continue
		}

		// 如果目录日期超过30天，删除整个目录
		if dirDate.Before(cutoffDate) {
			dirPath := filepath.Join(h.baseLogDir, dirName)
			if err := os.RemoveAll(dirPath); err != nil {
				fmt.Printf("Failed to remove old log directory %s: %v\n", dirPath, err)
			} else {
				fmt.Printf("Removed old log directory: %s\n", dirPath)
			}
		}
	}
}

// closeFiles 关闭所有打开的文件
func (h *LevelFileHandler) closeFiles() {
	if h.appFile != nil {
		h.appFile.Close()
		h.appFile = nil
	}
	if h.infoFile != nil {
		h.infoFile.Close()
		h.infoFile = nil
	}
	if h.debugFile != nil {
		h.debugFile.Close()
		h.debugFile = nil
	}
	if h.warnFile != nil {
		h.warnFile.Close()
		h.warnFile = nil
	}
	if h.errorFile != nil {
		h.errorFile.Close()
		h.errorFile = nil
	}
}

func (h *LevelFileHandler) Handle(ctx context.Context, r slog.Record) error {
	// 检查是否需要归档历史日志
	h.archiveHistoryLogs()

	// 根据级别选择对应的文件
	var levelFile *os.File
	switch r.Level {
	case slog.LevelDebug:
		levelFile = h.debugFile
	case slog.LevelInfo:
		levelFile = h.infoFile
	case slog.LevelWarn:
		levelFile = h.warnFile
	case slog.LevelError:
		levelFile = h.errorFile
	default:
		levelFile = h.infoFile
	}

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
		message = fmt.Sprintf("%s %s", message, joinStrings(values, " "))
	}

	// 格式化为对齐的列: 时间(毫秒) [级别] [协程ID] [文件:行号] 消息
	logLine := fmt.Sprintf("%-23s [%-5s] [goroutine-%-3s] [%-15s:%-4d] %s\n",
		r.Time.Format("2006-01-02 15:04:05.000"),
		r.Level.String(),
		logCtx.GoroutineID,
		logCtx.Filename,
		logCtx.Line,
		message)

	// 写入对应级别的文件
	if levelFile != nil {
		if _, err := levelFile.WriteString(logLine); err != nil {
			return err
		}
	}

	// 同时写入统一的app.log文件
	if h.appFile != nil {
		if _, err := h.appFile.WriteString(logLine); err != nil {
			return err
		}
	}

	return nil
}

// joinStrings 简单的字符串连接函数
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

func (h *LevelFileHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return true
}

func (h *LevelFileHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *LevelFileHandler) WithGroup(name string) slog.Handler {
	return h
}

// Close 关闭所有文件句柄
func (h *LevelFileHandler) Close() error {
	h.closeFiles()
	return nil
}
