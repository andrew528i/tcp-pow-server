package config

import (
	"fmt"
	"time"

	"github.com/master/pow/internal/errs"
)

type ClientConfig struct {
	ServerAddr     string
	ConnectTimeout time.Duration
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	SolveTimeout   time.Duration
}

func (c *ClientConfig) Validate() error {
	if c.ServerAddr == "" {
		return fmt.Errorf("%w: server address is required", errs.ErrInvalidConfig)
	}
	if c.ConnectTimeout <= 0 {
		return fmt.Errorf("%w: connect timeout must be positive", errs.ErrInvalidConfig)
	}
	return nil
}

func LoadClientConfig() *ClientConfig {
	return &ClientConfig{
		ServerAddr:     getEnv("SERVER_ADDR", "localhost:8080"),
		ConnectTimeout: time.Duration(getEnvInt("CONNECT_TIMEOUT_SEC", 10)) * time.Second,
		ReadTimeout:    time.Duration(getEnvInt("READ_TIMEOUT_SEC", 10)) * time.Second,
		WriteTimeout:   time.Duration(getEnvInt("WRITE_TIMEOUT_SEC", 10)) * time.Second,
		SolveTimeout:   time.Duration(getEnvInt("SOLVE_TIMEOUT_SEC", 60)) * time.Second,
	}
}
