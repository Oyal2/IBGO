package client

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Oyal2/IBGO/internal/ratelimit"
	"github.com/Oyal2/IBGO/internal/transport"
)

const (
	defaultHost                   = "127.0.0.1"
	defaultPort                   = 4001 // IB Gateway live.
	defaultPaperPort              = 4002 // IB Gateway paper.
	defaultTWSPort                = 7496 // TWS live.
	defaultTWSPaperPort           = 7497 // TWS paper.
	defaultClientID               = 0
	defaultConnectTimeout         = 10 * time.Second
	defaultShutdownTimeout        = 5 * time.Second
	defaultRateLimit              = 45 // msgs/sec (IB enforces 50; we leave headroom).
	defaultTickBufSize            = 4096
	defaultOrderBufSize           = 256
	defaultBarBufSize             = 1024
	defaultErrorBufSize           = 256
	defaultPositionBufSize        = 256
	defaultAccountBufSize         = 256
	defaultSystemBufSize          = 64
	defaultContractBufSize        = 256
	defaultPortfolioBufSize       = 256
	defaultExecutionBufSize       = 256
	defaultCommissionBufSize      = 256
	defaultAccountSummaryBufSize  = 256
	defaultFundamentalDataBufSize = 16
	defaultSymbolSamplesBufSize   = 16
	defaultPnLBufSize             = 256
	defaultDepthBufSize           = 4096
	defaultDepthExchangesBufSize  = 4
	defaultTickByTickBufSize      = 4096
	defaultHistoricalTicksBufSize = 16
	defaultOptionChainBufSize     = 64
	defaultHeadTimestampBufSize   = 16
	defaultHistogramBufSize       = 16
	defaultScheduleBufSize        = 4
	defaultScannerDataBufSize     = 256
	defaultScannerParamsBufSize   = 2
	defaultPositionsMultiBufSize  = 256
	defaultAccountMultiBufSize    = 256
	defaultNewsBulletinsBufSize   = 16
	defaultNewsProvidersBufSize   = 2
	defaultNewsArticlesBufSize    = 4
	defaultHistoricalNewsBufSize  = 64
	defaultTickNewsBufSize        = 64
	defaultWshBufSize             = 16
	defaultFABufSize              = 2
	defaultSoftDollarTiersBufSize = 2
	defaultFamilyCodesBufSize     = 2
	defaultSmartComponentsBufSize = 2
	defaultMarketRulesBufSize     = 4
	defaultDisplayGroupsBufSize   = 4
	defaultVerifyBufSize          = 4
)

// options holds all configuration for the Client. Not exported —
// users configure via Option functions passed to New().
type options struct {
	host  string
	port  int
	isTWS bool // true when targeting TWS instead of IB Gateway.

	clientID int

	connectTimeout  time.Duration
	shutdownTimeout time.Duration

	rateLimit int

	autoReconnect    bool
	reconnectInitial time.Duration
	reconnectMax     time.Duration

	readOnlyOrders bool

	// Handshake extensibility hooks (usually empty; assigned by IB).
	connectOptions       string
	optionalCapabilities string

	logger *slog.Logger

	// Injectable dependencies.
	transporter transport.Transporter // nil = create default TCPTransporter
	rateLimiter ratelimit.RateLimiter // nil = create default TokenBucketLimiter

	// Channel buffer sizes.
	tickBufSize            int
	orderBufSize           int
	barBufSize             int
	errorBufSize           int
	positionBufSize        int
	accountBufSize         int
	systemBufSize          int
	contractBufSize        int
	portfolioBufSize       int
	executionBufSize       int
	commissionBufSize      int
	accountSummaryBufSize  int
	fundamentalDataBufSize int
	symbolSamplesBufSize   int
	pnlBufSize             int
	depthBufSize           int
	depthExchangesBufSize  int
	tickByTickBufSize      int
	historicalTicksBufSize int
	optionChainBufSize     int
	headTimestampBufSize   int
	histogramBufSize       int
	scheduleBufSize        int
	scannerDataBufSize     int
	scannerParamsBufSize   int
	positionsMultiBufSize  int
	accountMultiBufSize    int
	newsBulletinsBufSize   int
	newsProvidersBufSize   int
	newsArticlesBufSize    int
	historicalNewsBufSize  int
	tickNewsBufSize        int
	wshBufSize             int
	faBufSize              int
	softDollarTiersBufSize int
	familyCodesBufSize     int
	smartComponentsBufSize int
	marketRulesBufSize     int
	displayGroupsBufSize   int
	verifyBufSize          int
}

// Option configures the Client. Pass options to New().
type Option func(*options)

// WithConnectOptions sets the connection options string appended to the
// handshake version range (e.g. "+PACEAPI"). Only needed when IB has
// assigned specific connection options to your account.
func WithConnectOptions(connectOptions string) Option {
	return func(o *options) {
		o.connectOptions = connectOptions
	}
}

// WithOptionalCapabilities sets the optional capabilities string sent in
// the startAPI message.
func WithOptionalCapabilities(capabilities string) Option {
	return func(o *options) {
		o.optionalCapabilities = capabilities
	}
}

// WithGateway sets the IB Gateway host and port.
// Default: 127.0.0.1:4001 (IB Gateway live).
func WithGateway(host string, port int) Option {
	return func(o *options) {
		o.host = host
		o.port = port
	}
}

// WithTWS switches from IB Gateway (default) to TWS.
// Sets the port to 7496 (TWS live). Combine with [WithPaperTrading]
// for TWS paper (7497).
//
//	client.New(client.WithTWS())                        // TWS live  :7496
//	client.New(client.WithTWS(), client.WithPaperTrading()) // TWS paper :7497
func WithTWS() Option {
	return func(o *options) {
		o.isTWS = true
		o.port = defaultTWSPort
	}
}

// WithTransporter injects a custom Transporter implementation.
// When set, the client uses this instead of creating its own
// TCPTransporter. Useful for testing, TLS, or replay transports.
func WithTransporter(t transport.Transporter) Option {
	return func(o *options) {
		o.transporter = t
	}
}

// WithRateLimiter injects a custom RateLimiter implementation.
// When set, the client uses this instead of creating its own
// TokenBucketLimiter. Useful for sharing a limiter across
// multiple clients or disabling rate limiting in tests.
func WithRateLimiter(l ratelimit.RateLimiter) Option {
	return func(o *options) {
		o.rateLimiter = l
	}
}

// WithClientID sets the client identifier. IB Gateway supports up to
// 32 simultaneous client connections, each with a unique ID.
// Client ID 0 is the "master" client with special privileges.
// Default: 0.
func WithClientID(id int) Option {
	return func(o *options) {
		o.clientID = id
	}
}

// WithPaperTrading overrides the port to the paper trading port.
// Uses 4002 for IB Gateway or 7497 for TWS (if [WithTWS] was applied first).
//
//	client.New(client.WithPaperTrading())                   // Gateway paper :4002
//	client.New(client.WithTWS(), client.WithPaperTrading()) // TWS paper     :7497
func WithPaperTrading() Option {
	return func(o *options) {
		if o.isTWS {
			o.port = defaultTWSPaperPort
		} else {
			o.port = defaultPaperPort
		}
	}
}

// WithConnectTimeout sets how long Connect() waits for the full
// handshake and NextValidID before returning an error.
// Default: 10s.
func WithConnectTimeout(d time.Duration) Option {
	return func(o *options) {
		o.connectTimeout = d
	}
}

// WithShutdownTimeout sets the maximum time Disconnect() waits
// to drain in-flight messages before forcing closure.
// Default: 5s.
func WithShutdownTimeout(d time.Duration) Option {
	return func(o *options) {
		o.shutdownTimeout = d
	}
}

// WithRateLimit sets the outbound message rate in messages per second.
// IB enforces a hard limit of 50 msg/s across all connected clients.
// Default: 45 (leaves headroom for other clients).
func WithRateLimit(msgsPerSec int) Option {
	return func(o *options) {
		if msgsPerSec > 0 {
			o.rateLimit = msgsPerSec
		}
	}
}

// WithAutoReconnect enables automatic reconnection with exponential
// backoff when the connection is lost. IB Gateway disconnects daily
// at ~23:45 ET for maintenance.
// Default: false.
func WithAutoReconnect(enabled bool) Option {
	return func(o *options) {
		o.autoReconnect = enabled
	}
}

// WithReconnectBackoff configures the initial and maximum backoff
// durations for reconnection attempts.
// Default: initial=1s, max=30s (doubles each attempt).
func WithReconnectBackoff(initial, max time.Duration) Option {
	return func(o *options) {
		o.reconnectInitial = initial
		o.reconnectMax = max
	}
}

// WithReadOnlyOrders prevents PlaceOrder and CancelOrder from sending
// messages. Useful for monitoring-only applications.
// Default: false.
func WithReadOnlyOrders(enabled bool) Option {
	return func(o *options) {
		o.readOnlyOrders = enabled
	}
}

// WithLogger sets the structured logger for the client.
// The library uses log/slog exclusively — no fmt.Printf or log.Printf.
// Default: slog.Default().
func WithLogger(l *slog.Logger) Option {
	return func(o *options) {
		if l != nil {
			o.logger = l
		}
	}
}

// WithTickBufferSize sets the buffer size for the Ticks channel.
// Increase for high-frequency data to avoid backpressure.
// Default: 4096.
func WithTickBufferSize(size int) Option {
	return func(o *options) {
		if size > 0 {
			o.tickBufSize = size
		}
	}
}

// WithOrderBufferSize sets the buffer size for the Orders channel.
// Default: 256.
func WithOrderBufferSize(size int) Option {
	return func(o *options) {
		if size > 0 {
			o.orderBufSize = size
		}
	}
}

// WithBarBufferSize sets the buffer size for the Bars channel.
// Default: 1024.
func WithBarBufferSize(size int) Option {
	return func(o *options) {
		if size > 0 {
			o.barBufSize = size
		}
	}
}

// WithErrorBufferSize sets the buffer size for the Errors channel.
// Default: 256.
func WithErrorBufferSize(size int) Option {
	return func(o *options) {
		if size > 0 {
			o.errorBufSize = size
		}
	}
}

// WithPortfolioBufferSize sets the buffer size for the Portfolio channel.
// Default: 256.
func WithPortfolioBufferSize(size int) Option {
	return func(o *options) {
		if size > 0 {
			o.portfolioBufSize = size
		}
	}
}

// WithExecutionBufferSize sets the buffer size for the Executions channel.
// Default: 256.
func WithExecutionBufferSize(size int) Option {
	return func(o *options) {
		if size > 0 {
			o.executionBufSize = size
		}
	}
}

// WithCommissionBufferSize sets the buffer size for the Commissions channel.
// Default: 256.
func WithCommissionBufferSize(size int) Option {
	return func(o *options) {
		if size > 0 {
			o.commissionBufSize = size
		}
	}
}

// WithAccountSummaryBufferSize sets the buffer size for the AccountSummary channel.
// Default: 256.
func WithAccountSummaryBufferSize(size int) Option {
	return func(o *options) {
		if size > 0 {
			o.accountSummaryBufSize = size
		}
	}
}

// defaultOptions returns a fully populated options struct with safe defaults.
func defaultOptions() options {
	return options{
		host:                   defaultHost,
		port:                   defaultPort,
		clientID:               defaultClientID,
		connectTimeout:         defaultConnectTimeout,
		shutdownTimeout:        defaultShutdownTimeout,
		rateLimit:              defaultRateLimit,
		autoReconnect:          false,
		reconnectInitial:       1 * time.Second,
		reconnectMax:           30 * time.Second,
		readOnlyOrders:         false,
		logger:                 slog.Default(),
		tickBufSize:            defaultTickBufSize,
		orderBufSize:           defaultOrderBufSize,
		barBufSize:             defaultBarBufSize,
		errorBufSize:           defaultErrorBufSize,
		positionBufSize:        defaultPositionBufSize,
		accountBufSize:         defaultAccountBufSize,
		systemBufSize:          defaultSystemBufSize,
		contractBufSize:        defaultContractBufSize,
		portfolioBufSize:       defaultPortfolioBufSize,
		executionBufSize:       defaultExecutionBufSize,
		commissionBufSize:      defaultCommissionBufSize,
		accountSummaryBufSize:  defaultAccountSummaryBufSize,
		fundamentalDataBufSize: defaultFundamentalDataBufSize,
		symbolSamplesBufSize:   defaultSymbolSamplesBufSize,
		pnlBufSize:             defaultPnLBufSize,
		depthBufSize:           defaultDepthBufSize,
		depthExchangesBufSize:  defaultDepthExchangesBufSize,
		tickByTickBufSize:      defaultTickByTickBufSize,
		historicalTicksBufSize: defaultHistoricalTicksBufSize,
		optionChainBufSize:     defaultOptionChainBufSize,
		headTimestampBufSize:   defaultHeadTimestampBufSize,
		histogramBufSize:       defaultHistogramBufSize,
		scheduleBufSize:        defaultScheduleBufSize,
		scannerDataBufSize:     defaultScannerDataBufSize,
		scannerParamsBufSize:   defaultScannerParamsBufSize,
		positionsMultiBufSize:  defaultPositionsMultiBufSize,
		accountMultiBufSize:    defaultAccountMultiBufSize,
		newsBulletinsBufSize:   defaultNewsBulletinsBufSize,
		newsProvidersBufSize:   defaultNewsProvidersBufSize,
		newsArticlesBufSize:    defaultNewsArticlesBufSize,
		historicalNewsBufSize:  defaultHistoricalNewsBufSize,
		tickNewsBufSize:        defaultTickNewsBufSize,
		wshBufSize:             defaultWshBufSize,
		faBufSize:              defaultFABufSize,
		softDollarTiersBufSize: defaultSoftDollarTiersBufSize,
		familyCodesBufSize:     defaultFamilyCodesBufSize,
		smartComponentsBufSize: defaultSmartComponentsBufSize,
		marketRulesBufSize:     defaultMarketRulesBufSize,
		displayGroupsBufSize:   defaultDisplayGroupsBufSize,
		verifyBufSize:          defaultVerifyBufSize,
	}
}

// validateOptions checks for invalid configuration.
func validateOptions(o options) error {
	if o.host == "" {
		return errors.New("host cannot be empty")
	}
	if o.port <= 0 || o.port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got %d", o.port)
	}
	if o.clientID < 0 {
		return fmt.Errorf("client ID must be non-negative, got %d", o.clientID)
	}
	if o.rateLimit <= 0 {
		return fmt.Errorf("rate limit must be positive, got %d", o.rateLimit)
	}
	return nil
}
