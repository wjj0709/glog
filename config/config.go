package config

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
)

// Config 配置结构体
type Config struct {
	Log LogConfig `mapstructure:"log"`
}

// LogConfig 日志配置
type LogConfig struct {
	Dir     string `mapstructure:"dir"`      // 日志文件存储目录
	MaxSize int    `mapstructure:"max_size"` // 单个日志文件最大大小(MB)
	MaxDays int    `mapstructure:"max_days"` // 日志文件最长保存天数
}

var GlobalConfig *Config

// LoadConfig 加载配置文件
func LoadConfig(configPath string) error {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	// 设置默认值
	viper.SetDefault("log.dir", "logs")
	viper.SetDefault("log.max_size", 10)
	viper.SetDefault("log.max_days", 30)

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	GlobalConfig = &Config{}
	if err := viper.Unmarshal(GlobalConfig); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	log.Printf("配置加载成功: %+v", GlobalConfig)
	return nil
}
