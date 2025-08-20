package config

import (
	"errors"
	"fmt"

	"github.com/spf13/viper"
)

func InitViper(configPath string) error {
	viper.SetConfigFile(configPath)
	viper.AutomaticEnv() // 支持环境变量覆盖

	if err := viper.ReadInConfig(); err != nil {
		return errors.New(fmt.Sprintf("读取配置失败: %v", err))
	}

	var cfg FileConfig
	if err := viper.Unmarshal(&cfg); err != nil {
		return errors.New(fmt.Sprintf("配置绑定结构体失败: %v", err))
	}

	FileCfg = &cfg
	conf.Storage = cfg.StorageConf
	conf.Callback = cfg.CallbackConf
	conf.App = cfg.Application
	return nil
}
