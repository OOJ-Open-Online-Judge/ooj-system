package config

import (
	"fmt"
	"time"
)

type Root struct {
	Postgres  Postgres  `mapstructure:"postgres"`
	Valkey    Valkey    `mapstructure:"valkey"`
	WebServer WebServer `mapstructure:"webserver"`
}

type Postgres struct {
	User       string        `mapstructure:"user"`
	Password   string        `mapstructure:"password"`
	Host       string        `mapstructure:"host"`
	Port       uint16        `mapstructure:"port"`
	Database   string        `mapstructure:"database"`
	SSLEnabled bool          `mapstructure:"ssl"`
	Timeout    time.Duration `mapstructure:"timeout"`
}

type Valkey struct {
	Host string `mapstructure:"host"`
	Port uint16 `mapstructure:"port"`
}

type WebServer struct {
	Port     string `mapstructure:"port"`
	LogLevel string `mapstructure:"loglevel"`
}

func (p *Postgres) GetURL() string {
	sslmode := "disable"
	if p.SSLEnabled {
		sslmode = "verify-full"
	}
	return fmt.Sprintf("postgres://%v:%v@%v:%v/%v?sslmode=%v", p.User, p.Password, p.Host, p.Port, p.Database, sslmode)
}
