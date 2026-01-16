package sdk

import (
	"log"
	"net/http"
	"time"
)

// Logger defines the logging interface
type Logger interface {
	Printf(format string, v ...interface{})
}

// DefaultLogger uses the standard log package
type DefaultLogger struct{}

func (l *DefaultLogger) Printf(format string, v ...interface{}) {
	log.Printf("[LiteGate SDK] "+format, v...)
}

// Option configures a LiteGate SDK client
type Option func(interface{})

// WithBaseURL sets the base URL for the LiteGate API
func WithBaseURL(url string) Option {
	return func(c interface{}) {
		switch v := c.(type) {
		case *RemoteClient:
			v.baseURL = url
		case *LocalClient:
			v.baseURL = url
		}
	}
}

// WithHTTPClient sets a custom HTTP client
func WithHTTPClient(client *http.Client) Option {
	return func(c interface{}) {
		switch v := c.(type) {
		case *RemoteClient:
			v.httpClient = client
		case *LocalClient:
			v.httpClient = client
		}
	}
}

// WithRefreshInterval sets how often to refresh flags from the server
func WithRefreshInterval(interval time.Duration) Option {
	return func(c interface{}) {
		switch v := c.(type) {
		case *RemoteClient:
			v.refreshInterval = interval
		case *LocalClient:
			v.refreshInterval = interval
		}
	}
}

// WithLogger sets a custom logger
func WithLogger(logger Logger) Option {
	return func(c interface{}) {
		switch v := c.(type) {
		case *RemoteClient:
			v.logger = logger
		case *LocalClient:
			v.logger = logger
		}
	}
}

// WithTimeout sets the HTTP request timeout
func WithTimeout(timeout time.Duration) Option {
	return func(c interface{}) {
		client := &http.Client{Timeout: timeout}
		switch v := c.(type) {
		case *RemoteClient:
			v.httpClient = client
		case *LocalClient:
			v.httpClient = client
		}
	}
}
