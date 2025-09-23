package main

import (
	"fmt"
	"log"
	"time"

	"glog/config"
	"glog/logger"
)

func main() {
	// 加载配置文件
	if err := config.LoadConfig("config.yaml"); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化日志系统
	if err := logger.Init(); err != nil {
		log.Fatalf("初始化日志系统失败: %v", err)
	}
	defer logger.Close()

	// 测试日志功能
	fmt.Println("开始测试日志功能...")

	// 测试不同级别的日志
	logger.Debug("这是一条DEBUG日志", "user", "张三", "action", "登录")
	logger.Info("这是一条INFO日志", "user", "李四", "action", "查看")
	logger.Warn("这是一条WARN日志", "user", "王五", "action", "修改")
	logger.Error("这是一条ERROR日志", "user", "赵六", "action", "删除")

	// 测试协程日志
	for i := 0; i < 3; i++ {
		go func(id int) {
			logger.Info(fmt.Sprintf("协程 %d 开始执行", id), "goroutine_id", id)
			time.Sleep(100 * time.Millisecond)
			logger.Info(fmt.Sprintf("协程 %d 执行完成", id), "goroutine_id", id)
		}(i)
	}

	// 等待协程完成
	time.Sleep(500 * time.Millisecond)

	// 测试大量日志（用于测试文件轮转）
	fmt.Println("开始测试文件轮转功能...")
	for i := 0; i < 200; i++ {
		logger.Info(fmt.Sprintf("批量测试日志 %d - 这是一条用于测试文件轮转功能的长日志消息，包含更多内容以便快速达到文件大小限制", i),
			"batch_id", i,
			"timestamp", time.Now().Unix(),
			"data", "这是一些额外的测试数据用于增加日志内容长度")

		if i%10 == 0 {
			logger.Warn(fmt.Sprintf("警告日志 %d", i), "batch_id", i)
		}
		if i%20 == 0 {
			logger.Error(fmt.Sprintf("错误日志 %d", i), "batch_id", i)
		}
	}
}
