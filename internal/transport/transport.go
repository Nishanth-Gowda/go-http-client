package transport

import (
	"crypto/tls"
	"net"
	"net/http"
	"time"

	"go-http-client/config"
)

// DefaultTransportConfig returns a TransportConfig with sensible defaults.
func DefaultTransportConfig() *TransportConfig {
	return &TransportConfig{
		DialTimeout:           config.DefaultConnectionTimeout,
		TLSHandshakeTimeout:   config.DefaultTLSHandshakeTimeout,
		ResponseHeaderTimeout: config.DefaultResponseHeaderTimeout,
		KeepAlive:             config.DefaultKeepAlive,
		Pool:                  DefaultPoolConfig(),
		DisableKeepAlives:     false,
		ForceHTTP2:            true,
	}
}

type TransportConfig struct {
	// Timeouts
	DialTimeout           time.Duration // Connection establishment
	TLSHandshakeTimeout   time.Duration // TLS negotiation
	ResponseHeaderTimeout time.Duration // Wait for headers
	KeepAlive             time.Duration // TCP keep-alive probe

	// Pool settings (embed or reference)
	Pool *PoolConfig

	// Optional TLS config
	TLSConfig *tls.Config

	// Feature flags
	DisableKeepAlives bool
	ForceHTTP2        bool
}

func NewTransport(config TransportConfig) *http.Transport {
	return &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   config.DialTimeout,
			KeepAlive: config.KeepAlive,
		}).DialContext,
		TLSHandshakeTimeout:   config.TLSHandshakeTimeout,
		ResponseHeaderTimeout: config.ResponseHeaderTimeout,
		MaxIdleConns:          config.Pool.MaxIdleConns,
		MaxIdleConnsPerHost:   config.Pool.MaxIdleConnsPerHost,
		IdleConnTimeout:       config.Pool.IdleConnTimeout,
		MaxConnsPerHost:       config.Pool.MaxConnsPerHost,
		TLSClientConfig:       config.TLSConfig,
		DisableKeepAlives:     config.DisableKeepAlives,
		ForceAttemptHTTP2:     config.ForceHTTP2,
	}
}
