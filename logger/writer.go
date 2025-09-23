package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LogWriter 日志写入器接口
type LogWriter interface {
	io.Writer
	Close() error
}

// MultiWriter 多重写入器
type MultiWriter struct {
	writers []LogWriter
	mu      sync.RWMutex
}

// NewMultiWriter 创建多重写入器
func NewMultiWriter(writers ...LogWriter) *MultiWriter {
	return &MultiWriter{
		writers: writers,
	}
}

// Write 写入数据
func (mw *MultiWriter) Write(p []byte) (n int, err error) {
	mw.mu.RLock()
	defer mw.mu.RUnlock()

	for _, w := range mw.writers {
		if _, err := w.Write(p); err != nil {
			return 0, err
		}
	}
	return len(p), nil
}

// Close 关闭所有写入器
func (mw *MultiWriter) Close() error {
	mw.mu.Lock()
	defer mw.mu.Unlock()

	for _, w := range mw.writers {
		if err := w.Close(); err != nil {
			return err
		}
	}
	return nil
}

// ConsoleWriter 控制台写入器
type ConsoleWriter struct {
	writer io.Writer
}

// NewConsoleWriter 创建控制台写入器
func NewConsoleWriter() *ConsoleWriter {
	return &ConsoleWriter{
		writer: os.Stdout,
	}
}

// Write 写入到控制台
func (cw *ConsoleWriter) Write(p []byte) (n int, err error) {
	return cw.writer.Write(p)
}

// Close 关闭控制台写入器
func (cw *ConsoleWriter) Close() error {
	return nil
}

// FileWriter 文件写入器
type FileWriter struct {
	filename    string
	maxSize     int64 // 最大文件大小(字节)
	currentSize int64
	file        *os.File
	mu          sync.Mutex
}

// NewFileWriter 创建文件写入器
func NewFileWriter(filename string, maxSizeMB int) (*FileWriter, error) {
	// 确保目录存在
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("创建目录失败: %w", err)
	}

	fw := &FileWriter{
		filename: filename,
		maxSize:  int64(maxSizeMB) * 1024 * 1024, // 转换为字节
	}

	if err := fw.openFile(); err != nil {
		return nil, err
	}

	return fw, nil
}

// openFile 打开文件
func (fw *FileWriter) openFile() error {
	file, err := os.OpenFile(fw.filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}

	fw.file = file

	// 获取当前文件大小
	if stat, err := file.Stat(); err == nil {
		fw.currentSize = stat.Size()
	}

	return nil
}

// Write 写入文件
func (fw *FileWriter) Write(p []byte) (n int, err error) {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	// 检查是否需要轮转
	if fw.currentSize+int64(len(p)) > fw.maxSize {
		if err := fw.rotate(); err != nil {
			return 0, fmt.Errorf("文件轮转失败: %w", err)
		}
	}

	n, err = fw.file.Write(p)
	if err != nil {
		return n, fmt.Errorf("写入文件失败: %w", err)
	}

	fw.currentSize += int64(n)

	// 同步到磁盘
	if err := fw.file.Sync(); err != nil {
		return n, fmt.Errorf("同步文件失败: %w", err)
	}

	return n, nil
}

// rotate 轮转文件
func (fw *FileWriter) rotate() error {
	// 同步并关闭当前文件
	if fw.file != nil {
		if err := fw.file.Sync(); err != nil {
			return fmt.Errorf("同步文件失败: %w", err)
		}
		if err := fw.file.Close(); err != nil {
			return fmt.Errorf("关闭文件失败: %w", err)
		}
	}

	// 生成备份文件名
	timestamp := time.Now().Format("20060102_150405")
	backupName := fmt.Sprintf("%s.%s", fw.filename, timestamp)

	// 检查原文件是否存在
	if _, err := os.Stat(fw.filename); err == nil {
		// 重命名当前文件为备份文件
		if err := os.Rename(fw.filename, backupName); err != nil {
			return fmt.Errorf("备份文件失败: %w", err)
		}
		fmt.Printf("日志文件轮转: %s -> %s\n", fw.filename, backupName)
	}

	// 重置当前大小
	fw.currentSize = 0

	// 重新打开文件
	if err := fw.openFile(); err != nil {
		return fmt.Errorf("重新打开文件失败: %w", err)
	}
	
	fmt.Printf("创建新日志文件: %s\n", fw.filename)
	return nil
}

// Close 关闭文件写入器
func (fw *FileWriter) Close() error {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	if fw.file != nil {
		return fw.file.Close()
	}
	return nil
}
