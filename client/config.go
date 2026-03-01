package client

import "time"

// Config holds connection parameters for an IB Gateway/TWS client.
//
// Config is the data-oriented counterpart to [Option]. Config fields
// represent static, serializable values (host, port, client ID) that
// an application might load from environment variables, a config file,
// command-line flags, or any other source. [Option] functions handle
// behavioral concerns that require Go objects (custom logger, injected
// transporter, buffer sizes).
//
// Use [DefaultConfig] for a fully populated starting point, then
// mutate fields and call [Config.Build] to create a [Client].
//
// The pattern follows go.uber.org/zap:
//
//	cfg := client.DefaultConfig()
//	cfg.Port = 4002
//	c, err := cfg.Build(client.WithLogger(myLogger))
//
// For pure-options usage without Config, use [New] directly:
//
//	c, err := client.New(client.WithGateway("10.0.0.1", 4002))
type Config struct {
	// Host is the IB Gateway/TWS hostname or IP.
	// Default: "127.0.0.1".
	Host string

	// Port is the IB Gateway/TWS port.
	// Default: 4001 (Gateway live). Common values: 4002 (Gateway paper),
	// 7496 (TWS live), 7497 (TWS paper).
	Port int

	// ClientID identifies this connection. IB supports 0-32 simultaneous
	// clients. Client 0 is the "master" with special privileges.
	// Default: 0.
	ClientID int

	// AutoReconnect enables automatic reconnection with exponential
	// backoff when the connection drops.
	// Default: false.
	AutoReconnect bool

	// RateLimit is the outbound message rate in messages per second.
	// IB enforces 50 msg/s; the default leaves headroom.
	// Default: 45.
	RateLimit int

	// ReadOnly prevents PlaceOrder and CancelOrder from sending.
	// Useful for monitoring-only applications.
	// Default: false.
	ReadOnly bool

	// ConnectTimeout is how long Connect() waits for the handshake
	// and NextValidID before returning an error.
	// Default: 10s.
	ConnectTimeout time.Duration

	// ShutdownTimeout is the maximum time Disconnect() waits
	// to drain in-flight messages before forcing closure.
	// Default: 5s.
	ShutdownTimeout time.Duration
}

// DefaultConfig returns a Config with the same defaults as [New].
//
//	cfg := client.DefaultConfig()
//	cfg.Port = 4002
//	c, err := cfg.Build()
func DefaultConfig() Config {
	return Config{
		Host:            defaultHost,
		Port:            defaultPort,
		ClientID:        defaultClientID,
		RateLimit:       defaultRateLimit,
		ConnectTimeout:  defaultConnectTimeout,
		ShutdownTimeout: defaultShutdownTimeout,
	}
}

// Build creates a [Client] from this Config. Options are applied after
// Config values, so they can override or extend the configuration with
// behavioral concerns (logger, transporter, buffer sizes).
//
//	cfg := client.DefaultConfig()
//	cfg.Host = "10.0.0.1"
//	c, err := cfg.Build(client.WithLogger(myLogger))
func (c Config) Build(opts ...Option) (*Client, error) {
	return New(append(c.toOptions(), opts...)...)
}

// toOptions converts Config fields into the equivalent Option slice.
func (c Config) toOptions() []Option {
	var opts []Option

	if c.Host != "" || c.Port != 0 {
		host := c.Host
		if host == "" {
			host = defaultHost
		}
		port := c.Port
		if port == 0 {
			port = defaultPort
		}
		opts = append(opts, WithGateway(host, port))
	}

	if c.ClientID != 0 {
		opts = append(opts, WithClientID(c.ClientID))
	}
	if c.AutoReconnect {
		opts = append(opts, WithAutoReconnect(true))
	}
	if c.RateLimit != 0 {
		opts = append(opts, WithRateLimit(c.RateLimit))
	}
	if c.ReadOnly {
		opts = append(opts, WithReadOnlyOrders(true))
	}
	if c.ConnectTimeout != 0 {
		opts = append(opts, WithConnectTimeout(c.ConnectTimeout))
	}
	if c.ShutdownTimeout != 0 {
		opts = append(opts, WithShutdownTimeout(c.ShutdownTimeout))
	}

	return opts
}
