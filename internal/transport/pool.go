package transport

import (
	"errors"
	config "go-http-client/config"
	"time"
)

// PoolConfig holds the configuration for the transport pool.
type PoolConfig struct {
	MaxIdleConns        int
	MaxIdleConnsPerHost int
	IdleConnTimeout     time.Duration
	MaxConnsPerHost     int
}

// NewPool creates a new transport pool with the given configuration.
func NewPool(config PoolConfig) *PoolConfig {
	return &PoolConfig{
		MaxIdleConns:        config.MaxIdleConns,
		MaxIdleConnsPerHost: config.MaxIdleConnsPerHost,
		IdleConnTimeout:     config.IdleConnTimeout,
		MaxConnsPerHost:     config.MaxConnsPerHost,
	}
}

// DefaultPoolConfig returns a default transport pool configuration.
func DefaultPoolConfig() *PoolConfig {
	return &PoolConfig{
		MaxIdleConns:        config.DefaultMaxIdleConns,
		MaxIdleConnsPerHost: config.DefaultMaxIdleConnsPerHost,
		IdleConnTimeout:     config.DefaultIdleConnTimeout,
		MaxConnsPerHost:     config.DefaultMaxConnsPerHost,
	}
}

func (p *PoolConfig) Validate() error {
	if p.MaxIdleConns < 0 {
		return errors.New("max idle conns must be non-negative")
	}
	if p.MaxIdleConnsPerHost < 0 {
		return errors.New("max idle conns per host must be non-negative")
	}
	if p.IdleConnTimeout < 0 {
		return errors.New("idle conn timeout must be non-negative")
	}
	if p.MaxConnsPerHost < 0 {
		return errors.New("max conns per host must be non-negative")
	}
	return nil
}
