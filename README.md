# Go日志工具 (GLog)

基于Go语言的log/slog包实现的功能完整的日志工具，支持多级别日志分离、文件轮转、控制台输出等功能。

## 功能特性

### 1. 格式化日志输出
- **时间**: 精确到毫秒的时间戳 (2006-01-02 15:04:05.000)
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **协程名**: 当前协程ID (G-1, G-2, ...)
- **文件信息**: 打印日志的文件名和行号
- **日志内容**: 支持格式化和属性输出
- **对齐格式**: 所有字段都进行了格式化对齐，便于阅读

### 2. 多级别日志分离
- `debug.log`: 仅记录DEBUG级别日志
- `info.log`: 仅记录INFO级别日志  
- `warn.log`: 仅记录WARN级别日志
- `error.log`: 仅记录ERROR级别日志
- `all.log`: 记录所有级别的日志

### 3. 控制台输出
- 所有日志同时在控制台打印
- 保持与文件相同的格式化输出

### 4. 配置文件支持
使用Viper工具读取YAML配置文件，支持以下配置项：
```yaml
log:
  dir: "./logs"        # 日志文件存储目录
  max_size: 10         # 单个日志文件最大大小(MB)
  max_days: 30         # 日志文件最长保存天数
  level: "INFO"        # 日志级别
```

### 5. 文件轮转功能
- 当日志文件大小超过配置的最大值时，自动备份当前文件
- 备份文件名格式: `原文件名.20060102_150405`
- 创建新文件继续记录日志

### 6. 自动清理功能
- 每天自动检查并清理过期的备份日志文件
- 根据配置的`max_days`参数决定保留天数

## 项目结构

```
glog/
├── config/
│   └── config.go          # 配置文件处理
├── logger/
│   ├── formatter.go       # 自定义日志格式化器
│   ├── writer.go         # 日志写入器实现
│   └── logger.go         # 日志管理器
├── logs/                 # 日志文件目录
├── config.yaml           # 配置文件
├── go.mod               # Go模块文件
├── main.go              # 主程序
└── README.md            # 说明文档
```

## 使用方法

### 1. 安装依赖
```bash
go mod tidy
```

### 2. 配置文件
编辑 `config.yaml` 文件，设置日志相关参数：
```yaml
log:
  dir: "./logs"
  max_size: 10
  max_days: 30
  level: "INFO"
```

### 3. 在代码中使用
```go
package main

import (
    "glog/config"
    "glog/logger"
)

func main() {
    // 加载配置
    if err := config.LoadConfig("config.yaml"); err != nil {
        panic(err)
    }
    
    // 初始化日志系统
    if err := logger.Init(); err != nil {
        panic(err)
    }
    defer logger.Close()
    
    // 使用日志
    logger.Debug("调试信息", "user", "张三")
    logger.Info("普通信息", "action", "登录")
    logger.Warn("警告信息", "reason", "密码错误")
    logger.Error("错误信息", "error", "连接失败")
}
```

格式化方法（类似 fmt.Printf）
- Debugf(format string, args ...any) - 格式化DEBUG日志
- Infof(format string, args ...any) - 格式化INFO日志
- Warnf(format string, args ...any) - 格式化WARN日志
- Errorf(format string, args ...any) - 格式化ERROR日志


换行方法（类似 fmt.Println）
- Debugln(args ...any) - DEBUG日志，自动换行
- Infoln(args ...any) - INFO日志，自动换行
- Warnln(args ...any) - WARN日志，自动换行
- Errorln(args ...any) - ERROR日志，自动换行

使用示例：
```go
// 格式化输出
logger.Debugf("用户 %s 登录成功，IP: %s", username, ip)
logger.Infof("处理请求耗时: %.2f ms", duration)
logger.Warnf("内存使用率达到 %d%%", memoryUsage)
logger.Errorf("数据库连接失败，重试次数: %d", retryCount)

// 自动换行输出
logger.Debugln("调试信息:", data)
logger.Infoln("服务启动完成")
logger.Warnln("警告:", "配置文件缺少某些参数")
logger.Errorln("错误:", err)
```

### 4. 运行程序
```bash
go run main.go
```

## 日志格式示例

```
2024-09-23 21:15:30.123 INFO  G-1        main.go:25           这是一条INFO日志 user=李四 action=查看
2024-09-23 21:15:30.124 WARN  G-2        main.go:26           这是一条WARN日志 user=王五 action=修改
2024-09-23 21:15:30.125 ERROR G-1        main.go:27           这是一条ERROR日志 user=赵六 action=删除
```

## 技术实现

### 核心组件

1. **CustomHandler**: 自定义slog处理器，实现格式化输出
2. **MultiWriter**: 多重写入器，支持同时写入多个目标
3. **FileWriter**: 文件写入器，支持文件轮转功能
4. **ConsoleWriter**: 控制台写入器
5. **配置管理**: 使用Viper读取YAML配置

### 关键特性

- **协程安全**: 所有写入器都使用互斥锁保证并发安全
- **自动轮转**: 基于文件大小的自动轮转机制
- **定时清理**: 后台协程定时清理过期日志
- **格式对齐**: 使用格式化字符串确保输出对齐
- **调用者信息**: 通过runtime包获取调用者文件名和行号

## 依赖项

- `github.com/spf13/viper`: 配置文件读取
- `log/slog`: Go标准库日志包
- `runtime`: 获取调用者信息和协程ID

## 注意事项

1. 确保有足够的磁盘空间存储日志文件
2. 根据实际需求调整`max_size`和`max_days`参数
3. 在生产环境中建议将日志级别设置为INFO或更高
4. 程序退出时会自动调用`logger.Close()`关闭所有文件句柄