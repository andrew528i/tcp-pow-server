package config

import (
	"fmt"
	"time"

	"github.com/master/pow/internal/errs"
)

type ServerConfig struct {
	Addr         string
	Difficulty   uint8
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

func (c *ServerConfig) Validate() error {
	if c.Addr == "" {
		return fmt.Errorf("%w: server address is required", errs.ErrInvalidConfig)
	}
	if c.Difficulty == 0 {
		return fmt.Errorf("%w: difficulty must be greater than 0", errs.ErrInvalidConfig)
	}
	if c.ReadTimeout <= 0 {
		return fmt.Errorf("%w: read timeout must be positive", errs.ErrInvalidConfig)
	}
	if c.WriteTimeout <= 0 {
		return fmt.Errorf("%w: write timeout must be positive", errs.ErrInvalidConfig)
	}
	return nil
}

func LoadServerConfig() *ServerConfig {
	return &ServerConfig{
		Addr:         getEnv("SERVER_ADDR", ":8080"),
		Difficulty:   uint8(getEnvInt("POW_DIFFICULTY", 20)),
		ReadTimeout:  time.Duration(getEnvInt("READ_TIMEOUT_SEC", 60)) * time.Second,
		WriteTimeout: time.Duration(getEnvInt("WRITE_TIMEOUT_SEC", 10)) * time.Second,
	}
}
