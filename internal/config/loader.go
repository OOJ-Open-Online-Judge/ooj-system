package config

import (
	"strings"

	"github.com/spf13/viper"
)

func Load() (*Root, error) {

	v := viper.New()
	v.SetConfigName("config")
	v.AddConfigPath("./internal/config")
	v.SetEnvPrefix("ooj")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Root
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
