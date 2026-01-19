package infra

import (
	"github.com/spf13/viper"
)

// Config 应用程序配置
type Config struct {
	// MongoDB配置
	MongoDBURI        string `mapstructure:"MONGODB_URI"`
	MongoDBDatabase   string `mapstructure:"MONGODB_DATABASE"`
	MongoDBCollection string `mapstructure:"MONGODB_COLLECTION"`

	// HTTP服务器配置
	HTTPPort string `mapstructure:"HTTP_PORT"`

	// gRPC服务器配置
	GRPCPort string `mapstructure:"GRPC_PORT"`

	// 日志配置
	LogLevel string `mapstructure:"LOG_LEVEL"`
	LogFile  string `mapstructure:"LOG_FILE"`

	// 转码任务存储配置
	TranscodeStorageType string `mapstructure:"TRANSCODE_STORAGE_TYPE"`
	TranscodeFileRoot    string `mapstructure:"TRANSCODE_FILE_ROOT"`

	// AK/SK 客户端存储配置
	ClientStorageType string `mapstructure:"CLIENT_STORAGE_TYPE"`
	ClientFileRoot    string `mapstructure:"CLIENT_FILE_ROOT"`

	// 任务调度配置
	SchedulerConcurrency int `mapstructure:"SCHEDULER_CONCURRENCY"` // 并行度

	// FFmpeg 与文件路径配置
	FFmpegPath          string `mapstructure:"FFMPEG_PATH"`
	FFmpegOutputRoot    string `mapstructure:"FFMPEG_OUTPUT_ROOT/output"`
	FFmpegOutputBaseURL string `mapstructure:"FFMPEG_OUTPUT_BASE_URL"`
	SharedRootDir       string `mapstructure:"SHARED_ROOT_DIR/shared"`
	TempDir             string `mapstructure:"TEMP_DIR/tmp"`

	// gorm
	DB_DSN string `mapstructure:"DB_DSN"`
}

func (receiver *Config) SetDefaults() {
	// 设置默认值
	receiver.MongoDBURI = "mongodb://localhost:27017"
	receiver.MongoDBDatabase = "transcode"
	receiver.MongoDBCollection = "transcode"
	receiver.HTTPPort = "8051"
	receiver.GRPCPort = "50051"
	receiver.LogLevel = "info"
	receiver.LogFile = "logs/app.log"
	receiver.TranscodeStorageType = "file"
	receiver.TranscodeFileRoot = "./data/tasks"
	receiver.ClientStorageType = "file"
	receiver.ClientFileRoot = "./data/clients"
	receiver.SchedulerConcurrency = 3
	receiver.FFmpegPath = "ffmpeg"
	receiver.FFmpegOutputRoot = "./data/output"
	receiver.FFmpegOutputBaseURL = ""
	receiver.SharedRootDir = "./data/shared"
	receiver.TempDir = "./data/tmp"
}

// LoadConfig 从多种源加载配置
func LoadConfig(configPath string) (*Config, error) {
	// 创建Viper实例
	v := viper.New()

	// 支持从.env文件加载
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	// 读取配置文件，如果不存在也不报错
	_ = v.ReadInConfig()

	// 支持环境变量
	v.AutomaticEnv()

	// 绑定环境变量前缀（可选）
	v.SetEnvPrefix("APP")

	// 解析配置到结构体
	var config Config
	// 设置默认值
	config.SetDefaults()
	if err := v.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
