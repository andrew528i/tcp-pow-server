package config

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/master/pow/internal/errs"
)

func TestServerConfig_Validate(t *testing.T) {
	tests := []struct {
		name        string
		config      *ServerConfig
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			config: &ServerConfig{
				Addr:         ":8080",
				Difficulty:   20,
				ReadTimeout:  time.Minute,
				WriteTimeout: time.Second * 10,
			},
			expectError: false,
		},
		{
			name: "empty address",
			config: &ServerConfig{
				Addr:         "",
				Difficulty:   20,
				ReadTimeout:  time.Minute,
				WriteTimeout: time.Second * 10,
			},
			expectError: true,
			errorMsg:    "server address is required",
		},
		{
			name: "zero difficulty",
			config: &ServerConfig{
				Addr:         ":8080",
				Difficulty:   0,
				ReadTimeout:  time.Minute,
				WriteTimeout: time.Second * 10,
			},
			expectError: true,
			errorMsg:    "difficulty must be greater than 0",
		},
		{
			name: "zero read timeout",
			config: &ServerConfig{
				Addr:         ":8080",
				Difficulty:   20,
				ReadTimeout:  0,
				WriteTimeout: time.Second * 10,
			},
			expectError: true,
			errorMsg:    "read timeout must be positive",
		},
		{
			name: "negative write timeout",
			config: &ServerConfig{
				Addr:         ":8080",
				Difficulty:   20,
				ReadTimeout:  time.Minute,
				WriteTimeout: -time.Second,
			},
			expectError: true,
			errorMsg:    "write timeout must be positive",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.expectError {
				require.ErrorIs(t, err, errs.ErrInvalidConfig)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestClientConfig_Validate(t *testing.T) {
	tests := []struct {
		name        string
		config      *ClientConfig
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			config: &ClientConfig{
				ServerAddr:     "localhost:8080",
				ConnectTimeout: time.Second * 10,
				ReadTimeout:    time.Second * 10,
				WriteTimeout:   time.Second * 10,
				SolveTimeout:   time.Minute,
			},
			expectError: false,
		},
		{
			name: "empty server address",
			config: &ClientConfig{
				ServerAddr:     "",
				ConnectTimeout: time.Second * 10,
			},
			expectError: true,
			errorMsg:    "server address is required",
		},
		{
			name: "zero connect timeout",
			config: &ClientConfig{
				ServerAddr:     "localhost:8080",
				ConnectTimeout: 0,
			},
			expectError: true,
			errorMsg:    "connect timeout must be positive",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.expectError {
				require.ErrorIs(t, err, errs.ErrInvalidConfig)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestErrInvalidConfig_Unwrap(t *testing.T) {
	cfg := &ServerConfig{Addr: ""}
	err := cfg.Validate()

	require.Error(t, err)
	assert.True(t, errors.Is(err, errs.ErrInvalidConfig))
}
