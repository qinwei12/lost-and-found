package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	App struct {
		Name string
		Port string
	}

	Database struct {
		Host    string
		MaxIdle int
		MaxConn int
	}

	Auth struct {
		JwtSecret string
	}
}

var AppConfig *Config

func InitConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")

	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}

	AppConfig = &Config{}

	if err := viper.Unmarshal(AppConfig); err != nil {
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}

	// TODO 初始化数据库
	initDB()
}
