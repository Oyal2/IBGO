package client

import (
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// DefaultConfig
// ---------------------------------------------------------------------------

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	assertStr(t, "Host", cfg.Host, defaultHost)
	assertInt(t, "Port", cfg.Port, defaultPort)
	assertInt(t, "ClientID", cfg.ClientID, defaultClientID)
	assertInt(t, "RateLimit", cfg.RateLimit, defaultRateLimit)
	assertBool(t, "AutoReconnect", cfg.AutoReconnect, false)
	assertBool(t, "ReadOnly", cfg.ReadOnly, false)

	if cfg.ConnectTimeout != defaultConnectTimeout {
		t.Errorf("ConnectTimeout = %v, want %v", cfg.ConnectTimeout, defaultConnectTimeout)
	}
	if cfg.ShutdownTimeout != defaultShutdownTimeout {
		t.Errorf("ShutdownTimeout = %v, want %v", cfg.ShutdownTimeout, defaultShutdownTimeout)
	}
}

// ---------------------------------------------------------------------------
// Config.Build
// ---------------------------------------------------------------------------

func TestConfig_Build_Defaults(t *testing.T) {
	cfg := DefaultConfig()
	c, err := cfg.Build()
	if err != nil {
		t.Fatal(err)
	}

	assertStr(t, "host", c.opts.host, defaultHost)
	assertInt(t, "port", c.opts.port, defaultPort)
	assertInt(t, "clientID", c.opts.clientID, defaultClientID)
	assertInt(t, "rateLimit", c.opts.rateLimit, defaultRateLimit)
}

func TestConfig_Build_AllFields(t *testing.T) {
	cfg := Config{
		Host:            "10.0.0.5",
		Port:            4002,
		ClientID:        7,
		AutoReconnect:   true,
		RateLimit:       30,
		ReadOnly:        true,
		ConnectTimeout:  20 * time.Second,
		ShutdownTimeout: 15 * time.Second,
	}
	c, err := cfg.Build()
	if err != nil {
		t.Fatal(err)
	}

	assertStr(t, "host", c.opts.host, "10.0.0.5")
	assertInt(t, "port", c.opts.port, 4002)
	assertInt(t, "clientID", c.opts.clientID, 7)
	assertBool(t, "autoReconnect", c.opts.autoReconnect, true)
	assertInt(t, "rateLimit", c.opts.rateLimit, 30)
	assertBool(t, "readOnlyOrders", c.opts.readOnlyOrders, true)

	if c.opts.connectTimeout != 20*time.Second {
		t.Errorf("connectTimeout = %v, want 20s", c.opts.connectTimeout)
	}
	if c.opts.shutdownTimeout != 15*time.Second {
		t.Errorf("shutdownTimeout = %v, want 15s", c.opts.shutdownTimeout)
	}
}

func TestConfig_Build_ZeroValueUsesNewDefaults(t *testing.T) {
	c, err := Config{}.Build()
	if err != nil {
		t.Fatal(err)
	}

	assertStr(t, "host", c.opts.host, defaultHost)
	assertInt(t, "port", c.opts.port, defaultPort)
	assertInt(t, "rateLimit", c.opts.rateLimit, defaultRateLimit)
}

func TestConfig_Build_HostOnly(t *testing.T) {
	cfg := Config{Host: "10.0.0.1"}
	c, err := cfg.Build()
	if err != nil {
		t.Fatal(err)
	}

	assertStr(t, "host", c.opts.host, "10.0.0.1")
	assertInt(t, "port", c.opts.port, defaultPort)
}

func TestConfig_Build_PortOnly(t *testing.T) {
	cfg := Config{Port: 4002}
	c, err := cfg.Build()
	if err != nil {
		t.Fatal(err)
	}

	assertStr(t, "host", c.opts.host, defaultHost)
	assertInt(t, "port", c.opts.port, 4002)
}

func TestConfig_Build_OptionsOverrideConfig(t *testing.T) {
	cfg := Config{Host: "config-host", Port: 4002}
	c, err := cfg.Build(WithGateway("option-host", 9999))
	if err != nil {
		t.Fatal(err)
	}

	assertStr(t, "host", c.opts.host, "option-host")
	assertInt(t, "port", c.opts.port, 9999)
}

func TestConfig_Build_WithPaperTrading(t *testing.T) {
	cfg := DefaultConfig()
	c, err := cfg.Build(WithPaperTrading())
	if err != nil {
		t.Fatal(err)
	}

	assertInt(t, "port", c.opts.port, defaultPaperPort)
}
