package config

import (
	"log"

	"github.com/spf13/viper"
)

var Config = struct {
	Server struct {
		Port         int      `mapstructure:"port"`
		Mode         string   `mapstructure:"mode"`
		UploadDir    string   `mapstructure:"upload_dir"`
		MaxFileSize  int      `mapstructure:"max_file_size"`
		AllowedTypes []string `mapstructure:"allowed_types"`
	} `mapstructure:"server"`

	Database struct {
		Driver       string `mapstructure:"driver"`
		Host         string `mapstructure:"host"`
		Port         int    `mapstructure:"port"`
		Username     string `mapstructure:"username"`
		Password     string `mapstructure:"password"`
		DBName       string `mapstructure:"dbname"`
		Charset      string `mapstructure:"charset"`
		ParseTime    bool   `mapstructure:"parseTime"`
		Loc          string `mapstructure:"loc"`
		MaxIdleConns int    `mapstructure:"maxIdleConns"`
		MaxOpenConns int    `mapstructure:"maxOpenConns"`
	} `mapstructure:"database"`

	JWT struct {
		Secret string `mapstructure:"secret"`
		Expire int    `mapstructure:"expire"`
	} `mapstructure:"jwt"`

	WeChat struct {
		AppID  string `mapstructure:"appid"`
		Secret string `mapstructure:"secret"`
	} `mapstructure:"wechat"`

	AI struct {
		Provider string `mapstructure:"provider"`
		Aliyun   struct {
			BaseURL     string  `mapstructure:"baseUrl"`
			APIKey      string  `mapstructure:"apiKey"`
			Model       string  `mapstructure:"model"`
			MaxTokens   int     `mapstructure:"maxTokens"`
			Temperature float64 `mapstructure:"temperature"`
		} `mapstructure:"aliyun"`
		OpenAI struct {
			BaseURL     string  `mapstructure:"baseUrl"`
			APIKey      string  `mapstructure:"apiKey"`
			Model       string  `mapstructure:"model"`
			MaxTokens   int     `mapstructure:"maxTokens"`
			Temperature float64 `mapstructure:"temperature"`
		} `mapstructure:"openai"`
	} `mapstructure:"ai"`

	Bilibili struct {
		APIKey             string  `mapstructure:"api_key"`
		TempDir            string  `mapstructure:"temp_dir"`
		MaxSegmentDuration float64 `mapstructure:"max_segment_duration"`
		MaxConcurrency     int     `mapstructure:"max_concurrency"`
		Timeout            int     `mapstructure:"timeout"`
	} `mapstructure:"bilibili"`

	TTS struct {
		Provider string `mapstructure:"provider"`
		Aliyun   struct {
			BaseUrl string `mapstructure:"baseUrl"`
			APIKey  string `mapstructure:"apiKey"`
			Model   string `mapstructure:"model"`
			Voices  []struct {
				Name        string `mapstructure:"name"`
				Value       string `mapstructure:"value"`
				Description string `mapstructure:"description"`
			} `mapstructure:"voices"`
		} `mapstructure:"aliyun"`
	} `mapstructure:"tts"`
}{}

func InitConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("configs")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("读取配置文件失败: %v", err)
	}

	if err := viper.Unmarshal(&Config); err != nil {
		log.Fatalf("解析配置文件失败: %v", err)
	}
}
