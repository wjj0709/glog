package config

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Log LogConfig `mapstructure:"log"`
	App AppConfig `mapstructure:"app"`
}

// LogConfig 日志配置
type LogConfig struct {
	Directory string `mapstructure:"directory"`
}

// AppConfig 应用配置
type AppConfig struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
}

var globalConfig *Config

// InitConfig 初始化配置
func InitConfig(configPath string) error {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	if configPath != "" {
		viper.SetConfigFile(configPath)
	} else {
		// 默认配置文件路径
		viper.AddConfigPath(".")
		viper.AddConfigPath("./config")
		viper.AddConfigPath("/etc/glog/")
	}

	// 设置默认值
	viper.SetDefault("log.directory", "logs")
	viper.SetDefault("app.name", "glog")
	viper.SetDefault("app.version", "1.0.0")

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// 配置文件未找到，使用默认值
			log.Printf("配置文件未找到，使用默认配置")
		} else {
			return fmt.Errorf("读取配置文件失败: %w", err)
		}
	}

	// 解析配置到结构体
	globalConfig = &Config{}
	if err := viper.Unmarshal(globalConfig); err != nil {
		return fmt.Errorf("解析配置失败: %w", err)
	}

	log.Printf("配置加载成功，日志目录: %s", globalConfig.Log.Directory)
	return nil
}

// GetConfig 获取全局配置
func GetConfig() *Config {
	if globalConfig == nil {
		// 如果配置未初始化，使用默认配置
		log.Println("配置未初始化，使用默认配置")
		return &Config{
			Log: LogConfig{Directory: "logs"},
			App: AppConfig{Name: "glog", Version: "1.0.0"},
		}
	}
	return globalConfig
}

// GetLogDirectory 获取日志目录配置
func GetLogDirectory() string {
	return GetConfig().Log.Directory
}
