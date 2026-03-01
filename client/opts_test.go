package client

import (
	"log/slog"
	"os"
	"testing"
	"time"
)

func TestDefaultOptions(t *testing.T) {
	o := defaultOptions()

	assertStr(t, "host", o.host, defaultHost)
	assertInt(t, "port", o.port, defaultPort)
	assertInt(t, "clientID", o.clientID, defaultClientID)
	assertDur(t, "connectTimeout", o.connectTimeout, defaultConnectTimeout)
	assertDur(t, "shutdownTimeout", o.shutdownTimeout, defaultShutdownTimeout)
	assertInt(t, "rateLimit", o.rateLimit, defaultRateLimit)
	assertBool(t, "autoReconnect", o.autoReconnect, false)
	assertBool(t, "readOnlyOrders", o.readOnlyOrders, false)
	assertInt(t, "tickBufSize", o.tickBufSize, defaultTickBufSize)
	assertInt(t, "orderBufSize", o.orderBufSize, defaultOrderBufSize)
	assertInt(t, "barBufSize", o.barBufSize, defaultBarBufSize)
	assertInt(t, "errorBufSize", o.errorBufSize, defaultErrorBufSize)

	if o.logger == nil {
		t.Error("default logger is nil")
	}
	if o.transporter != nil {
		t.Error("default transporter should be nil")
	}
	if o.rateLimiter != nil {
		t.Error("default rateLimiter should be nil")
	}
}

func TestWithGateway(t *testing.T) {
	o := defaultOptions()
	WithGateway("10.0.0.1", 5000)(&o)

	assertStr(t, "host", o.host, "10.0.0.1")
	assertInt(t, "port", o.port, 5000)
}

func TestWithTWS(t *testing.T) {
	o := defaultOptions()
	WithGateway("192.168.1.1", 7496)(&o)

	assertStr(t, "host", o.host, "192.168.1.1")
	assertInt(t, "port", o.port, 7496)
}

func TestWithClientID(t *testing.T) {
	o := defaultOptions()
	WithClientID(7)(&o)

	assertInt(t, "clientID", o.clientID, 7)
}

func TestWithPaperTrading(t *testing.T) {
	o := defaultOptions()
	WithPaperTrading()(&o)

	assertInt(t, "port", o.port, defaultPaperPort)
}

func TestWithConnectTimeout(t *testing.T) {
	o := defaultOptions()
	WithConnectTimeout(30 * time.Second)(&o)

	assertDur(t, "connectTimeout", o.connectTimeout, 30*time.Second)
}

func TestWithShutdownTimeout(t *testing.T) {
	o := defaultOptions()
	WithShutdownTimeout(15 * time.Second)(&o)

	assertDur(t, "shutdownTimeout", o.shutdownTimeout, 15*time.Second)
}

func TestWithRateLimit(t *testing.T) {
	o := defaultOptions()
	WithRateLimit(25)(&o)
	assertInt(t, "rateLimit", o.rateLimit, 25)
}

func TestWithRateLimit_IgnoresZero(t *testing.T) {
	o := defaultOptions()
	WithRateLimit(0)(&o)
	assertInt(t, "rateLimit", o.rateLimit, defaultRateLimit)
}

func TestWithRateLimit_IgnoresNegative(t *testing.T) {
	o := defaultOptions()
	WithRateLimit(-5)(&o)
	assertInt(t, "rateLimit", o.rateLimit, defaultRateLimit)
}

func TestWithAutoReconnect(t *testing.T) {
	o := defaultOptions()
	WithAutoReconnect(true)(&o)
	assertBool(t, "autoReconnect", o.autoReconnect, true)
}

func TestWithReconnectBackoff(t *testing.T) {
	o := defaultOptions()
	WithReconnectBackoff(2*time.Second, 60*time.Second)(&o)

	assertDur(t, "reconnectInitial", o.reconnectInitial, 2*time.Second)
	assertDur(t, "reconnectMax", o.reconnectMax, 60*time.Second)
}

func TestWithReadOnlyOrders(t *testing.T) {
	o := defaultOptions()
	WithReadOnlyOrders(true)(&o)
	assertBool(t, "readOnlyOrders", o.readOnlyOrders, true)
}

func TestWithLogger(t *testing.T) {
	l := slog.New(slog.NewTextHandler(os.Stderr, nil))

	o := defaultOptions()
	WithLogger(l)(&o)

	if o.logger != l {
		t.Error("logger not set")
	}
}

func TestWithLogger_NilIgnored(t *testing.T) {
	o := defaultOptions()
	original := o.logger
	WithLogger(nil)(&o)

	if o.logger != original {
		t.Error("nil logger should be ignored")
	}
}

func TestWithTransporter(t *testing.T) {
	mt := newMockTransport()
	o := defaultOptions()
	WithTransporter(mt)(&o)

	if o.transporter != mt {
		t.Error("transporter not set")
	}
}

func TestWithRateLimiter(t *testing.T) {
	nl := &noopLimiter{}
	o := defaultOptions()
	WithRateLimiter(nl)(&o)

	if o.rateLimiter != nl {
		t.Error("rateLimiter not set")
	}
}

func TestWithTickBufferSize(t *testing.T) {
	o := defaultOptions()
	WithTickBufferSize(8192)(&o)
	assertInt(t, "tickBufSize", o.tickBufSize, 8192)
}

func TestWithTickBufferSize_IgnoresZero(t *testing.T) {
	o := defaultOptions()
	WithTickBufferSize(0)(&o)
	assertInt(t, "tickBufSize", o.tickBufSize, defaultTickBufSize)
}

func TestWithOrderBufferSize(t *testing.T) {
	o := defaultOptions()
	WithOrderBufferSize(512)(&o)
	assertInt(t, "orderBufSize", o.orderBufSize, 512)
}

func TestWithBarBufferSize(t *testing.T) {
	o := defaultOptions()
	WithBarBufferSize(2048)(&o)
	assertInt(t, "barBufSize", o.barBufSize, 2048)
}

func TestWithErrorBufferSize(t *testing.T) {
	o := defaultOptions()
	WithErrorBufferSize(128)(&o)
	assertInt(t, "errorBufSize", o.errorBufSize, 128)
}

func TestWithPortfolioBufferSize(t *testing.T) {
	o := defaultOptions()
	WithPortfolioBufferSize(512)(&o)
	assertInt(t, "portfolioBufSize", o.portfolioBufSize, 512)
}

func TestWithPortfolioBufferSize_IgnoresZero(t *testing.T) {
	o := defaultOptions()
	WithPortfolioBufferSize(0)(&o)
	assertInt(t, "portfolioBufSize", o.portfolioBufSize, defaultPortfolioBufSize)
}

func TestWithExecutionBufferSize(t *testing.T) {
	o := defaultOptions()
	WithExecutionBufferSize(512)(&o)
	assertInt(t, "executionBufSize", o.executionBufSize, 512)
}

func TestWithExecutionBufferSize_IgnoresZero(t *testing.T) {
	o := defaultOptions()
	WithExecutionBufferSize(0)(&o)
	assertInt(t, "executionBufSize", o.executionBufSize, defaultExecutionBufSize)
}

func TestWithCommissionBufferSize(t *testing.T) {
	o := defaultOptions()
	WithCommissionBufferSize(128)(&o)
	assertInt(t, "commissionBufSize", o.commissionBufSize, 128)
}

func TestWithCommissionBufferSize_IgnoresZero(t *testing.T) {
	o := defaultOptions()
	WithCommissionBufferSize(0)(&o)
	assertInt(t, "commissionBufSize", o.commissionBufSize, defaultCommissionBufSize)
}

func TestWithAccountSummaryBufferSize(t *testing.T) {
	o := defaultOptions()
	WithAccountSummaryBufferSize(512)(&o)
	assertInt(t, "accountSummaryBufSize", o.accountSummaryBufSize, 512)
}

func TestWithAccountSummaryBufferSize_IgnoresZero(t *testing.T) {
	o := defaultOptions()
	WithAccountSummaryBufferSize(0)(&o)
	assertInt(t, "accountSummaryBufSize", o.accountSummaryBufSize, defaultAccountSummaryBufSize)
}

func TestOptions_Chaining(t *testing.T) {
	c, err := New(
		WithGateway("10.0.0.1", 4002),
		WithClientID(3),
		WithPaperTrading(),
		WithRateLimit(30),
		WithAutoReconnect(true),
	)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	assertStr(t, "host", c.opts.host, "10.0.0.1")
	// PaperTrading applied after Gateway, so port is 4002.
	assertInt(t, "port", c.opts.port, defaultPaperPort)
	assertInt(t, "clientID", c.opts.clientID, 3)
	assertInt(t, "rateLimit", c.opts.rateLimit, 30)
	assertBool(t, "autoReconnect", c.opts.autoReconnect, true)
}

func TestValidateOptions_ValidPort(t *testing.T) {
	o := defaultOptions()
	o.port = 65535
	if err := validateOptions(o); err != nil {
		t.Errorf("unexpected error for port 65535: %v", err)
	}
}

func TestValidateOptions_PortTooHigh(t *testing.T) {
	o := defaultOptions()
	o.port = 65536
	if err := validateOptions(o); err == nil {
		t.Error("expected error for port 65536")
	}
}

func TestValidateOptions_ZeroRateLimit(t *testing.T) {
	o := defaultOptions()
	o.rateLimit = 0
	if err := validateOptions(o); err == nil {
		t.Error("expected error for zero rateLimit")
	}
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func assertStr(t *testing.T, field, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", field, got, want)
	}
}

func assertInt(t *testing.T, field string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %d, want %d", field, got, want)
	}
}

func assertBool(t *testing.T, field string, got, want bool) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", field, got, want)
	}
}

func assertDur(t *testing.T, field string, got, want time.Duration) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", field, got, want)
	}
}
