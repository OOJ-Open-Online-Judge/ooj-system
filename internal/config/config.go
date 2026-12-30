package config

import "time"

type Root struct {
	Postgres  Postgres  `mapstructure:"postgres"`
	Valkey    Valkey    `mapstructure:"valkey"`
	WebServer WebServer `mapstructure:"webserver"`
}

type Postgres struct {
	Url     string        `mapstructure:"url"`
	Timeout time.Duration `mapstructure:"timeout"`
}

type Valkey struct {
	Url string `mapstructure:"url"`
}

type WebServer struct {
	Port     string `mapstructure:"port"`
	LogLevel string `mapstructure:"loglevel"`
}
