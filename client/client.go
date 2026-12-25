package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/internal/dispatcher"
	"github.com/Oyal2/IBGO/internal/protocol"
	"github.com/Oyal2/IBGO/internal/queue"
	"github.com/Oyal2/IBGO/internal/ratelimit"
	"github.com/Oyal2/IBGO/internal/transport"
)

// Sentinel errors returned by Client methods.
var (
	ErrNotConnected     = errors.New("ibgo: not connected")
	ErrAlreadyConnected = errors.New("ibgo: already connected")
	ErrConnectTimeout   = errors.New("ibgo: connection timed out waiting for NextValidID")
	ErrReadOnlyOrders   = errors.New("ibgo: order operations disabled (read-only mode)")
	ErrDisconnecting    = errors.New("ibgo: client is disconnecting")

	// ErrServerVersionTooLow is returned by requests that have no legacy
	// wire encoding at all (e.g. ReqConfig/UpdateConfig) when the
	// negotiated server version is below the feature's minimum. Every
	// other request in this package instead falls back to a legacy
	// encoding below its protobuf gate; these do not, matching the
	// official client's own hard error in this case.
	ErrServerVersionTooLow = errors.New("ibgo: server version too low for this request")
)

// Client is the primary interface for communicating with IB Gateway or TWS.
//
// All incoming data is delivered through typed Go channels accessible via
// Ticks(), Orders(), Bars(), Errors(), Positions(), Account(), System(),
// and Contracts(). Channels are created during New() and closed during
// Disconnect().
//
// Outgoing requests (SubscribeMarketData, PlaceOrder, etc.) are defined
// in their respective files (market_data.go, orders.go, etc.).
//
// Client is safe for concurrent use. Multiple goroutines may call request
// methods simultaneously. All writes are serialized through a dedicated
// write goroutine and rate-limited to stay within IB's 50 msg/s limit.
type Client struct {
	// Configuration (immutable after New).
	opts   options
	logger *slog.Logger

	// Transport layer — TCP connection, handshake, framing.
	transport transport.Transporter

	// Dispatcher — routes raw messages to typed channels.
	dispatcher dispatcher.Dispatcher

	// Rate limiter — token bucket, applied on the send path.
	limiter ratelimit.RateLimiter

	// --- Typed event channels (consumer-facing) ---
	// Created in New(), closed in Disconnect().

	ticks           chan event.Tick
	orders          chan event.Order
	bars            chan event.Bar
	errs            chan event.IBError
	positions       chan event.Position
	account         chan event.Account
	portfolio       chan event.Portfolio
	executions      chan event.Execution
	commissions     chan event.Commission
	accountSummary  chan event.AccountSummary
	system          chan event.System
	contracts       chan event.ContractDetails
	fundamentalData chan event.FundamentalData
	symbolSamples   chan event.SymbolSamples
	pnl             chan event.PnL
	depth           chan event.MarketDepth
	depthExchanges  chan event.DepthExchanges
	tickByTick      chan event.TickByTick
	historicalTicks chan event.HistoricalTicks
	optionChains    chan event.OptionChainParams
	headTimestamps  chan event.HeadTimestamp
	histograms      chan event.Histogram
	schedules       chan event.HistoricalSchedule
	scannerData     chan event.ScannerData
	scannerParams   chan event.ScannerParameters
	positionsMulti  chan event.PositionMulti
	accountMulti    chan event.AccountMulti
	newsBulletins   chan event.NewsBulletin
	newsProviders   chan event.NewsProviders
	newsArticles    chan event.NewsArticle
	historicalNews  chan event.HistoricalNews
	tickNews        chan event.TickNews
	wsh             chan event.Wsh
	fa              chan event.FA
	softDollarTiers chan event.SoftDollarTiers
	familyCodes     chan event.FamilyCodes
	smartComponents chan event.SmartComponents
	marketRules     chan event.MarketRule
	displayGroups   chan event.DisplayGroup
	verify          chan event.Verify

	// --- State ---

	state     atomic.Value // event.ConnState
	serverVer int          // Negotiated protocol version.
	connTime  string       // Server-reported connection time.

	// reconnectOffset cycles through client IDs when quick-disconnect patterns
	// suggest the base client ID is rejected (IB error 326). connectedAt records
	// the time setState(ConnStateConnected) was last called so handleConnectionLost
	// can detect brief connections indicative of a 326 rejection.
	connectedAt     atomic.Int64 // unix nanos; 0 until first reconnect
	reconnectOffset atomic.Int32 // 0..7; added to opts.clientID in reconnectLoop

	managedAccounts []string

	nextReqID   atomic.Int64 // Monotonically increasing request IDs.
	nextOrderID atomic.Int64 // Next valid order ID from IB.

	// orderIDReady is closed when NextValidID arrives for the current
	// connection and replaced on reconnect. Guarded by mu — waitForReady,
	// setNextOrderID, and reconnectLoop touch it from different goroutines.
	orderIDReady chan bool

	// connSeq numbers the installed connections, and lostSeq is the newest one
	// known to be lost. waitForReady compares them so that a loss noticed before
	// NextValidID is handled is not overwritten by Ready. Guarded by mu.
	connSeq int
	lostSeq int

	// --- Lifecycle ---

	ctx       context.Context    // Scoped to the client's lifetime.
	cancel    context.CancelFunc // Cancels ctx, triggering shutdown.
	wg        sync.WaitGroup     // Tracks all client-owned goroutines.
	closeOnce sync.Once          // Ensures event channels close exactly once.

	disconnectOnce sync.Once // Ensures Disconnect shuts down exactly once.

	// mu guards the fields that reconnection swaps out: transport,
	// dispatcher, limiter, serverVer, connTime, managedAccounts,
	// orderIDReady, connSeq, and lostSeq.
	mu sync.RWMutex
}

// New creates a new Client with the given options. The client is not
// connected — call Connect() to establish a connection.
//
// Example:
//
//	c, err := client.New(
//	    client.WithGateway("127.0.0.1", 4001),
//	    client.WithClientID(1),
//	    client.WithAutoReconnect(true),
//	    client.WithLogger(slog.Default()),
//	)
func New(opts ...Option) (*Client, error) {
	cfg := defaultOptions()
	for _, opt := range opts {
		opt(&cfg)
	}

	if err := validateOptions(cfg); err != nil {
		return nil, fmt.Errorf("ibgo: invalid options: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	c := &Client{
		opts:   cfg,
		logger: cfg.logger,

		// Create buffered channels. Sizes are configurable via options.
		ticks:           make(chan event.Tick, cfg.tickBufSize),
		orders:          make(chan event.Order, cfg.orderBufSize),
		bars:            make(chan event.Bar, cfg.barBufSize),
		errs:            make(chan event.IBError, cfg.errorBufSize),
		positions:       make(chan event.Position, cfg.positionBufSize),
		account:         make(chan event.Account, cfg.accountBufSize),
		system:          make(chan event.System, cfg.systemBufSize),
		contracts:       make(chan event.ContractDetails, cfg.contractBufSize),
		portfolio:       make(chan event.Portfolio, cfg.portfolioBufSize),
		executions:      make(chan event.Execution, cfg.executionBufSize),
		commissions:     make(chan event.Commission, cfg.commissionBufSize),
		accountSummary:  make(chan event.AccountSummary, cfg.accountSummaryBufSize),
		fundamentalData: make(chan event.FundamentalData, cfg.fundamentalDataBufSize),
		symbolSamples:   make(chan event.SymbolSamples, cfg.symbolSamplesBufSize),
		pnl:             make(chan event.PnL, cfg.pnlBufSize),
		depth:           make(chan event.MarketDepth, cfg.depthBufSize),
		depthExchanges:  make(chan event.DepthExchanges, cfg.depthExchangesBufSize),
		tickByTick:      make(chan event.TickByTick, cfg.tickByTickBufSize),
		historicalTicks: make(chan event.HistoricalTicks, cfg.historicalTicksBufSize),
		optionChains:    make(chan event.OptionChainParams, cfg.optionChainBufSize),
		headTimestamps:  make(chan event.HeadTimestamp, cfg.headTimestampBufSize),
		histograms:      make(chan event.Histogram, cfg.histogramBufSize),
		schedules:       make(chan event.HistoricalSchedule, cfg.scheduleBufSize),
		scannerData:     make(chan event.ScannerData, cfg.scannerDataBufSize),
		scannerParams:   make(chan event.ScannerParameters, cfg.scannerParamsBufSize),
		positionsMulti:  make(chan event.PositionMulti, cfg.positionsMultiBufSize),
		accountMulti:    make(chan event.AccountMulti, cfg.accountMultiBufSize),
		newsBulletins:   make(chan event.NewsBulletin, cfg.newsBulletinsBufSize),
		newsProviders:   make(chan event.NewsProviders, cfg.newsProvidersBufSize),
		newsArticles:    make(chan event.NewsArticle, cfg.newsArticlesBufSize),
		historicalNews:  make(chan event.HistoricalNews, cfg.historicalNewsBufSize),
		tickNews:        make(chan event.TickNews, cfg.tickNewsBufSize),
		wsh:             make(chan event.Wsh, cfg.wshBufSize),
		fa:              make(chan event.FA, cfg.faBufSize),
		softDollarTiers: make(chan event.SoftDollarTiers, cfg.softDollarTiersBufSize),
		familyCodes:     make(chan event.FamilyCodes, cfg.familyCodesBufSize),
		smartComponents: make(chan event.SmartComponents, cfg.smartComponentsBufSize),
		marketRules:     make(chan event.MarketRule, cfg.marketRulesBufSize),
		displayGroups:   make(chan event.DisplayGroup, cfg.displayGroupsBufSize),
		verify:          make(chan event.Verify, cfg.verifyBufSize),
		orderIDReady:    make(chan bool),

		ctx:    ctx,
		cancel: cancel,
	}

	c.state.Store(event.ConnStateDisconnected)
	// NextReqID uses Add(1), so a zero start yields 1 for the first
	// request, matching the documented behavior.
	c.nextReqID.Store(0)

	return c, nil
}

// ---------------------------------------------------------------------------
// Connection lifecycle
// ---------------------------------------------------------------------------

// Connect establishes a connection to IB Gateway/TWS and blocks until
// the client reaches the Ready state (NextValidID received) or the
// provided context expires.
//
// On success, all event channels are active and the client can accept
// requests. On failure, the client remains in the Disconnected state.
//
// If ctx is nil, an internal timeout from WithConnectTimeout is used.
//
// A client cannot be reused after Disconnect, or after a Connect that failed
// while waiting for NextValidID: Connect then returns ErrDisconnecting.
// Create a new client instead.
func (c *Client) Connect(ctx context.Context) error {
	if c.ctx.Err() != nil {
		return fmt.Errorf("client was shut down, create a new one: %w", ErrDisconnecting)
	}
	if c.State() != event.ConnStateDisconnected {
		return ErrAlreadyConnected
	}

	// Apply connect timeout if the caller didn't set a deadline.
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.opts.connectTimeout)
		defer cancel()
	}

	c.setState(event.ConnStateConnecting)

	// After a loss without auto-reconnect, the old connection is still here.
	c.releaseConnection()

	c.logger.Info("connecting",
		"host", c.opts.host,
		"port", c.opts.port,
		"client_id", c.opts.clientID,
	)

	// --- Step 1: Create and connect the transport layer. ---
	tp := c.opts.transporter
	if tp == nil {
		tp = transport.NewTCP(c.opts.host, c.opts.port, c.opts.clientID,
			c.opts.connectOptions, c.opts.optionalCapabilities, c.logger)
	}
	if err := tp.Connect(ctx); err != nil {
		c.setState(event.ConnStateDisconnected)
		return fmt.Errorf("ibgo: connect: %w", err)
	}

	c.mu.Lock()
	c.transport = tp
	c.connSeq++
	c.serverVer = tp.ServerVersion()
	c.connTime = tp.ConnectionTime()
	// Reset the orderID gate: an earlier connection may have left it closed.
	c.orderIDReady = make(chan bool)
	c.mu.Unlock()

	c.setState(event.ConnStateConnected)

	c.logger.Info("handshake complete",
		"server_version", c.serverVer,
		"connection_time", c.connTime,
	)

	// --- Step 2: Set/Create the rate limiter. ---
	lim := c.opts.rateLimiter
	if lim == nil {
		lim = ratelimit.NewTokenBucketLimiter(c.opts.rateLimit)
	}

	// --- Step 3: Create the dispatcher. ---
	c.mu.Lock()
	c.limiter = lim
	c.dispatcher = dispatcher.NewMessageDispatcher(
		c.ctx,
		dispatcher.Channels{
			Ticks:           c.ticks,
			Orders:          c.orders,
			Bars:            c.bars,
			Errors:          c.errs,
			Positions:       c.positions,
			Account:         c.account,
			Portfolio:       c.portfolio,
			Executions:      c.executions,
			Commissions:     c.commissions,
			AccountSummary:  c.accountSummary,
			System:          c.system,
			Contracts:       c.contracts,
			FundamentalData: c.fundamentalData,
			SymbolSamples:   c.symbolSamples,
			PnL:             c.pnl,
			Depth:           c.depth,
			DepthExchanges:  c.depthExchanges,
			TickByTick:      c.tickByTick,
			HistoricalTicks: c.historicalTicks,
			OptionChains:    c.optionChains,
			HeadTimestamps:  c.headTimestamps,
			Histograms:      c.histograms,
			Schedules:       c.schedules,
			ScannerData:     c.scannerData,
			ScannerParams:   c.scannerParams,
			PositionsMulti:  c.positionsMulti,
			AccountMulti:    c.accountMulti,
			NewsBulletins:   c.newsBulletins,
			NewsProviders:   c.newsProviders,
			NewsArticles:    c.newsArticles,
			HistoricalNews:  c.historicalNews,
			TickNews:        c.tickNews,
			Wsh:             c.wsh,
			FA:              c.fa,
			SoftDollarTiers: c.softDollarTiers,
			FamilyCodes:     c.familyCodes,
			SmartComponents: c.smartComponents,
			MarketRules:     c.marketRules,
			DisplayGroups:   c.displayGroups,
			Verify:          c.verify,
		},
		c.serverVer,
		c.logger,
		dispatcher.Callbacks{
			OnNextOrderID:     c.setNextOrderID,
			OnManagedAccounts: c.setManagedAccounts,
		},
	)
	c.mu.Unlock()

	// --- Step 4: Start the dispatch goroutine. ---

	c.wg.Add(1)
	go c.dispatchLoop()

	// --- Step 5: Wait for NextValidID (signals Ready state). ---

	if err := c.waitForReady(ctx); err != nil {
		// Teardown on failure.
		c.cancel()
		c.wg.Wait()

		// Take what is installed now, which a reconnect may have replaced, and
		// leave nothing for Disconnect to close again.
		c.mu.Lock()
		tp, lim = c.transport, c.limiter
		c.transport, c.limiter = nil, nil
		c.mu.Unlock()
		if err := tp.Close(); err != nil {
			c.logger.Warn("failed to close transport", "error", err)
		}
		lim.Close()
		c.setState(event.ConnStateDisconnected)
		return err
	}

	// --- Step 6: Emit system event. ---

	c.emitSystem(event.System{
		Type:        event.SystemTypeReady,
		Message:     "connected and ready",
		NextOrderID: int(c.nextOrderID.Load()),
		Timestamp:   time.Now(),
	})

	c.logger.Info("ready",
		"next_order_id", c.nextOrderID.Load(),
		"accounts", c.ManagedAccounts(),
	)

	return nil
}

// Disconnect gracefully shuts down the client. It:
//  1. Cancels the client context (signals all goroutines to stop).
//  2. Closes the transport (TCP connection).
//  3. Waits for all goroutines to exit (up to ShutdownTimeout).
//  4. Closes all event channels.
//
// After Disconnect returns, reading from any event channel will
// drain remaining buffered events and then receive zero values.
// Disconnect is safe to call multiple times, and in any state: after a lost
// connection or a failed Connect it still releases what is left.
func (c *Client) Disconnect() {
	c.disconnectOnce.Do(c.shutdown)
}

// shutdown does the work of Disconnect. It must not depend on the state, which
// is already Disconnected after a loss without auto-reconnect.
func (c *Client) shutdown() {
	c.logger.Info("disconnecting")

	c.setState(event.ConnStateDisconnected)

	// Signal all goroutines to stop.
	c.cancel()

	// Close the transport (unblocks the read loop).
	c.mu.RLock()
	tp := c.transport
	lim := c.limiter
	c.mu.RUnlock()

	if tp != nil {
		if err := tp.Close(); err != nil {
			c.logger.Warn("failed to close transport", "error", err)
		}
	}

	// Wait for goroutines with a timeout.
	done := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(done)
	}()

	channelsSafeToClose := true
	select {
	case <-done:
		// Clean exit.
	case <-time.After(c.opts.shutdownTimeout):
		// A goroutine is stuck and may still write to an event channel;
		// closing now would panic it. Leave the channels open — producers
		// stop via ctx cancellation instead.
		channelsSafeToClose = false
		c.logger.Warn("shutdown timeout exceeded; leaving event channels open",
			"timeout", c.opts.shutdownTimeout,
		)
	}

	// Stop the rate limiter.
	if lim != nil {
		lim.Close()
	}

	// Close all event channels. Consumers doing `range` will unblock.
	if channelsSafeToClose {
		c.closeChannels()
	}

	c.logger.Info("disconnected")
}

// ---------------------------------------------------------------------------
// Channel accessors (read-only)
// ---------------------------------------------------------------------------

// Ticks returns a read-only channel of market data tick events.
// The channel is closed when Disconnect() is called.
func (c *Client) Ticks() <-chan event.Tick { return c.ticks }

// Orders returns a read-only channel of order status events.
func (c *Client) Orders() <-chan event.Order { return c.orders }

// Bars returns a read-only channel of historical and real-time bar events.
func (c *Client) Bars() <-chan event.Bar { return c.bars }

// Errors returns a read-only channel of error and informational events from IB.
func (c *Client) Errors() <-chan event.IBError { return c.errs }

// Positions returns a read-only channel of position events.
func (c *Client) Positions() <-chan event.Position { return c.positions }

// Account returns a read-only channel of account value update events.
func (c *Client) Account() <-chan event.Account { return c.account }

// System returns a read-only channel of connection lifecycle events.
func (c *Client) System() <-chan event.System { return c.system }

// Contracts returns a read-only channel of contract details events.
func (c *Client) Contracts() <-chan event.ContractDetails { return c.contracts }

// Portfolio returns a read-only channel of portfolio position events with
// live market value and P&L. Delivered via ReqAccountUpdates subscription.
func (c *Client) Portfolio() <-chan event.Portfolio { return c.portfolio }

// Executions returns a read-only channel of execution (fill) events.
func (c *Client) Executions() <-chan event.Execution { return c.executions }

// Commissions returns a read-only channel of commission reports.
// Each Commission is correlated to an Execution by ExecID.
func (c *Client) Commissions() <-chan event.Commission { return c.commissions }

// AccountSummary returns a read-only channel of account summary events.
func (c *Client) AccountSummary() <-chan event.AccountSummary { return c.accountSummary }

// FundamentalData returns a read-only channel of Refinitiv/Reuters fundamental
// data report events. Events are delivered in response to ReqFundamentalData.
func (c *Client) FundamentalData() <-chan event.FundamentalData { return c.fundamentalData }

// SymbolSamples returns a read-only channel of symbol lookup results,
// delivered in response to ReqMatchingSymbols.
func (c *Client) SymbolSamples() <-chan event.SymbolSamples { return c.symbolSamples }

// PnL returns a read-only channel of profit-and-loss updates, delivered
// in response to ReqPnL and ReqPnLSingle subscriptions.
func (c *Client) PnL() <-chan event.PnL { return c.pnl }

// Depth returns a read-only channel of order-book updates, delivered in
// response to ReqMktDepth subscriptions.
func (c *Client) Depth() <-chan event.MarketDepth { return c.depth }

// DepthExchanges returns a read-only channel of depth-capable exchange
// listings, delivered in response to ReqMktDepthExchanges.
func (c *Client) DepthExchanges() <-chan event.DepthExchanges { return c.depthExchanges }

// TickByTick returns a read-only channel of tick-by-tick data, delivered
// in response to ReqTickByTickData subscriptions.
func (c *Client) TickByTick() <-chan event.TickByTick { return c.tickByTick }

// HistoricalTicks returns a read-only channel of historical tick batches,
// delivered in response to ReqHistoricalTicks.
func (c *Client) HistoricalTicks() <-chan event.HistoricalTicks { return c.historicalTicks }

// OptionChains returns a read-only channel of option chain parameters,
// delivered in response to ReqSecDefOptParams. The final event of a
// request has Done=true.
func (c *Client) OptionChains() <-chan event.OptionChainParams { return c.optionChains }

// HeadTimestamps returns a read-only channel of earliest-data timestamps,
// delivered in response to ReqHeadTimestamp.
func (c *Client) HeadTimestamps() <-chan event.HeadTimestamp { return c.headTimestamps }

// Histograms returns a read-only channel of histogram responses,
// delivered in response to ReqHistogramData.
func (c *Client) Histograms() <-chan event.Histogram { return c.histograms }

// Schedules returns a read-only channel of trading-schedule responses,
// delivered for ReqHistoricalData requests with whatToShow "SCHEDULE".
func (c *Client) Schedules() <-chan event.HistoricalSchedule { return c.schedules }

// ScannerData returns a read-only channel of market scanner result rows,
// delivered in response to ReqScannerSubscription. The final event of
// each scan snapshot has Done=true.
func (c *Client) ScannerData() <-chan event.ScannerData { return c.scannerData }

// ScannerParams returns a read-only channel of scanner parameters XML
// documents, delivered in response to ReqScannerParameters.
func (c *Client) ScannerParams() <-chan event.ScannerParameters { return c.scannerParams }

// PositionsMulti returns a read-only channel of position events,
// delivered in response to ReqPositionsMulti. The final event of each
// snapshot has Done=true.
func (c *Client) PositionsMulti() <-chan event.PositionMulti { return c.positionsMulti }

// AccountMulti returns a read-only channel of account value update
// events, delivered in response to ReqAccountUpdatesMulti. The final
// event of each snapshot has Done=true.
func (c *Client) AccountMulti() <-chan event.AccountMulti { return c.accountMulti }

// NewsBulletins returns a read-only channel of IB system news bulletins,
// delivered after ReqNewsBulletins.
func (c *Client) NewsBulletins() <-chan event.NewsBulletin { return c.newsBulletins }

// NewsProviders returns a read-only channel of news provider listings,
// delivered in response to ReqNewsProviders.
func (c *Client) NewsProviders() <-chan event.NewsProviders { return c.newsProviders }

// NewsArticles returns a read-only channel of news article bodies,
// delivered in response to ReqNewsArticle.
func (c *Client) NewsArticles() <-chan event.NewsArticle { return c.newsArticles }

// HistoricalNews returns a read-only channel of historical news headlines,
// delivered in response to ReqHistoricalNews. The final event of each
// request has Done=true.
func (c *Client) HistoricalNews() <-chan event.HistoricalNews { return c.historicalNews }

// TickNews returns a read-only channel of real-time news headlines tied to
// a market data subscription.
func (c *Client) TickNews() <-chan event.TickNews { return c.tickNews }

// Wsh returns a read-only channel of Wall Street Horizon responses,
// delivered in response to ReqWshMetaData (IsEvent=false) and
// ReqWshEventData (IsEvent=true).
func (c *Client) Wsh() <-chan event.Wsh { return c.wsh }

// FA returns a read-only channel of Financial Advisor configuration data,
// delivered in response to RequestFA (DataType/XML populated) and
// ReplaceFA (ReqID/Text populated, Done=true).
func (c *Client) FA() <-chan event.FA { return c.fa }

// SoftDollarTiers returns a read-only channel of the account's pre-defined
// soft dollar tiers, delivered in response to ReqSoftDollarTiers.
func (c *Client) SoftDollarTiers() <-chan event.SoftDollarTiers { return c.softDollarTiers }

// FamilyCodes returns a read-only channel of the account's family codes,
// delivered in response to ReqFamilyCodes.
func (c *Client) FamilyCodes() <-chan event.FamilyCodes { return c.familyCodes }

// SmartComponents returns a read-only channel of SMART-routing exchange
// bit maps, delivered in response to ReqSmartComponents.
func (c *Client) SmartComponents() <-chan event.SmartComponents { return c.smartComponents }

// MarketRules returns a read-only channel of price increment schedules,
// delivered in response to ReqMarketRule.
func (c *Client) MarketRules() <-chan event.MarketRule { return c.marketRules }

// DisplayGroups returns a read-only channel of TWS color-grouped window
// (display group) state, delivered in response to QueryDisplayGroups
// (Groups populated) and SubscribeToGroupEvents (Updated=true,
// ContractInfo populated).
func (c *Client) DisplayGroups() <-chan event.DisplayGroup { return c.displayGroups }

// Verify returns a read-only channel of IB's internal ISV verification
// handshake responses, delivered in response to VerifyRequest,
// VerifyMessage, VerifyAndAuthRequest, and VerifyAndAuthMessage.
func (c *Client) Verify() <-chan event.Verify { return c.verify }

// ---------------------------------------------------------------------------
// State accessors
// ---------------------------------------------------------------------------

// State returns the current connection state.
func (c *Client) State() event.ConnState {
	return c.state.Load().(event.ConnState)
}

// ServerVersion returns the negotiated protocol version with IB Gateway/TWS.
// Only valid after a successful Connect().
func (c *Client) ServerVersion() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.serverVer
}

// NextReqID returns a unique, monotonically increasing request ID.
// Safe for concurrent use.
func (c *Client) NextReqID() int {
	return int(c.nextReqID.Add(1))
}

// NextOrderID returns the next valid order ID and increments the counter.
// The initial value is set from IB's NextValidID message during Connect().
// Safe for concurrent use.
func (c *Client) NextOrderID() int {
	return int(c.nextOrderID.Add(1))
}

// ---------------------------------------------------------------------------
// Send path (used by request methods in other files)
// ---------------------------------------------------------------------------

// send transmits a pre-encoded message through the transport layer,
// applying rate limiting. This is the single send path — all outgoing
// messages flow through here.
//
// It is safe for concurrent use from multiple goroutines.
func (c *Client) send(ctx context.Context, data []byte) error {
	return c.sendFramed(ctx, data, false)
}

// sendProto transmits an already-protobuf-framed message (the output of
// protocol.FrameProto, used by proto-encoded requests at serverVersion >=
// MinServerVerProtobuf). FrameProto already emits the raw 4-byte big-endian
// msgId framing the server expects at 201+, so this path skips the
// legacy-to-raw-int reframing that send() applies — a legacy Encode* message
// still gets reframed, a proto-framed message passes through untouched.
func (c *Client) sendProto(ctx context.Context, data []byte) error {
	return c.sendFramed(ctx, data, true)
}

// sendFramed is the single send path. It rate-limits and writes data to the
// transport. When alreadyRawInt is false and serverVersion >= 201, the legacy
// ASCII-msgId framing is reframed to the raw 4-byte big-endian msgId format;
// when true (proto frames), the payload is sent verbatim.
func (c *Client) sendFramed(ctx context.Context, data []byte, alreadyRawInt bool) error {
	// Check connection state.
	if c.State() != event.ConnStateReady {
		return ErrNotConnected
	}

	c.mu.RLock()
	tp := c.transport
	lim := c.limiter
	c.mu.RUnlock()

	if tp == nil || lim == nil {
		return ErrNotConnected
	}

	// Rate limit.
	if err := lim.Wait(ctx); err != nil {
		return fmt.Errorf("ibgo: rate limit: %w", err)
	}

	// At/above MIN_SERVER_VER_PROTOBUF (201) the server expects a raw
	// 4-byte big-endian msgId prefix instead of the legacy ASCII msgId
	// field. Reframe here — the single send path — so the ~95 Encode*
	// functions stay byte-identical to their golden captures. Proto-framed
	// payloads (alreadyRawInt) already carry this framing and are exempt.
	if !alreadyRawInt && c.ServerVersion() >= protocol.MinServerVerProtobuf {
		reframed, err := protocol.ReframeRawInt(data)
		if err != nil {
			return fmt.Errorf("ibgo: reframe raw-int msgId: %w", err)
		}
		data = reframed
	}

	if err := tp.Send(data); err != nil {
		return fmt.Errorf("ibgo: send: %w", err)
	}

	return nil
}

// ---------------------------------------------------------------------------
// Internal: goroutines
// ---------------------------------------------------------------------------

// dispatchLoop moves raw messages from the transport to the dispatcher
// through an unbounded queue, mirroring the official clients' design
// (EReader thread → unbounded message queue → decode/callback thread).
//
// The feeder goroutine drains the transport as fast as messages arrive,
// so a slow event-channel consumer can never backpressure the socket
// reader — it only grows the queue. The drainer (this goroutine) decodes
// sequentially, preserving message order, and delivers events with
// lossless blocking sends.
func (c *Client) dispatchLoop() {
	defer c.wg.Done()

	c.mu.RLock()
	tp := c.transport
	disp := c.dispatcher
	seq := c.connSeq
	c.mu.RUnlock()

	if tp == nil || disp == nil {
		return
	}

	q := queue.NewUnbounded[[]byte](func(depth int) {
		c.logger.Warn("dispatch queue growing — a consumer is not draining its event channel",
			"depth", depth,
		)
	})

	// Feeder: transport → queue. Owns connection-loss detection.
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		defer q.Close()

		msgs := tp.Messages()
		for {
			select {
			case <-c.ctx.Done():
				return

			case data, ok := <-msgs:
				if !ok {
					// Transport closed the channel — connection lost.
					c.handleConnectionLost(seq)
					return
				}
				q.Push(data)
			}
		}
	}()

	// Drainer: queue → dispatcher → typed event channels. Processes
	// whatever is already queued even after close, then exits.
	for {
		data, ok := q.Pop()
		if !ok {
			return
		}
		disp.Dispatch(data)
	}
}

// ---------------------------------------------------------------------------
// Internal: connection helpers
// ---------------------------------------------------------------------------

// waitForReady blocks until NextValidID arrives for the current connection,
// which indicates IB Gateway is fully ready. It returns ErrNotConnected if
// that connection has been lost in the meantime.
func (c *Client) waitForReady(ctx context.Context) error {
	c.mu.RLock()
	gate, seq := c.orderIDReady, c.connSeq
	c.mu.RUnlock()

	select {
	case <-gate:
		// Under the same lock as handleConnectionLost: either the loss is
		// already recorded, or handleConnectionLost will see Ready and act.
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.lostSeq >= seq {
			return fmt.Errorf("connection lost before ready: %w", ErrNotConnected)
		}
		c.setState(event.ConnStateReady)
		return nil
	case <-ctx.Done():
		return ErrConnectTimeout
	}
}

func (c *Client) setManagedAccounts(accounts []string) {
	c.mu.Lock()
	c.managedAccounts = accounts
	c.mu.Unlock()

	c.logger.Info("managed accounts", "accounts", accounts)
}

// ManagedAccounts returns the account codes received from IB Gateway/TWS
// during connect. For single-account users this contains one entry.
// For Financial Advisor (FA) accounts it contains all sub-accounts.
//
// The returned slice is a copy — safe to modify.
func (c *Client) ManagedAccounts() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	out := make([]string, len(c.managedAccounts))
	copy(out, c.managedAccounts)
	return out
}

// handleConnectionLost is called when the transport's message channel
// closes unexpectedly. If auto-reconnect is enabled, it triggers
// the reconnection loop. seq is the connSeq of the lost connection.
func (c *Client) handleConnectionLost(seq int) {
	// During Disconnect the transport also closes; that is not a lost
	// connection, and spawning a reconnect loop would fight the shutdown.
	select {
	case <-c.ctx.Done():
		return
	default:
	}

	// If the connection lasted < 2 s, it was almost certainly rejected with
	// IB error 326 (client ID in use). Increment reconnectOffset so the next
	// attempt uses a different client ID. If the connection was long-lived,
	// reset the offset — the base ID is free again.
	if at := c.connectedAt.Load(); at != 0 {
		elapsed := time.Since(time.Unix(0, at))
		if elapsed < 2*time.Second {
			next := (c.reconnectOffset.Load() + 1) % 8
			c.reconnectOffset.Store(next)
			c.logger.Warn("brief connection lost — likely client ID rejected (326); cycling ID",
				"elapsed_ms", elapsed.Milliseconds(), "next_offset", next)
		} else {
			c.reconnectOffset.Store(0)
		}
	}

	c.logger.Warn("connection lost")

	c.emitSystem(event.System{
		Type:      event.SystemTypeDisconnected,
		Message:   "connection lost",
		Timestamp: time.Now(),
	})

	c.mu.Lock()
	defer c.mu.Unlock()
	c.lostSeq = max(c.lostSeq, seq)

	if !c.opts.autoReconnect {
		c.setState(event.ConnStateDisconnected)
		return
	}

	// A single reconnectLoop owns recovery. If one is already running
	// (state Reconnecting), this loss came from a transport it abandoned or
	// is still bringing up; lostSeq tells it about the latter. Don't spawn a
	// second loop.
	if c.State() == event.ConnStateReconnecting {
		return
	}

	c.setState(event.ConnStateReconnecting)
	c.wg.Add(1)
	go c.reconnectLoop()
}

// reconnectLoop attempts to re-establish the connection with
// exponential backoff.
func (c *Client) reconnectLoop() {
	defer c.wg.Done()

	c.releaseConnection()

	backoff := c.opts.reconnectInitial
	attempt := 0

	for {
		select {
		case <-c.ctx.Done():
			return
		default:
		}

		attempt++
		c.logger.Info("reconnecting",
			"attempt", attempt,
			"backoff", backoff,
		)

		c.emitSystem(event.System{
			Type:      event.SystemTypeReconnecting,
			Message:   fmt.Sprintf("reconnect attempt %d", attempt),
			Timestamp: time.Now(),
		})

		// Create a timeout context for this attempt.
		attemptCtx, attemptCancel := context.WithTimeout(c.ctx, c.opts.connectTimeout)

		tp := c.opts.transporter
		if tp == nil {
			// Apply reconnectOffset to cycle client IDs when the base ID is
			// still registered (IB error 326 causes quick-disconnect pattern).
			offset := int(c.reconnectOffset.Load())
			tryID := ((c.opts.clientID - 1 + offset) % 32) + 1
			tp = transport.NewTCP(c.opts.host, c.opts.port, tryID,
				c.opts.connectOptions, c.opts.optionalCapabilities, c.logger)
		}
		err := tp.Connect(attemptCtx)
		attemptCancel()
		if err == nil {
			err = c.finishReconnect(tp, attempt)
			if err == nil {
				return
			}
		}

		c.logger.Warn("reconnect failed",
			"attempt", attempt,
			"error", err,
			"next_backoff", backoff,
		)

		// Wait with exponential backoff.
		select {
		case <-c.ctx.Done():
			return
		case <-time.After(backoff):
		}

		// Double the backoff, capped at max.
		backoff *= 2
		if backoff > c.opts.reconnectMax {
			backoff = c.opts.reconnectMax
		}
	}
}

// releaseConnection stops the lost connection's transport and rate limiter,
// whose goroutines would otherwise outlive it. Ones supplied through options
// are left open, because the next connection reuses them.
func (c *Client) releaseConnection() {
	c.mu.RLock()
	tp, lim := c.transport, c.limiter
	c.mu.RUnlock()

	if tp != nil && c.opts.transporter == nil {
		if err := tp.Close(); err != nil {
			c.logger.Warn("failed to close lost transport", "error", err)
		}
	}
	if lim != nil && c.opts.rateLimiter == nil {
		lim.Close()
	}
}

// finishReconnect installs a freshly handshaken transport, restarts the
// dispatch pipeline, and waits for NextValidID — the same Ready gate that
// Connect uses. On any failure it tears the transport back down and
// returns an error so reconnectLoop applies backoff and retries; the
// connection state stays Reconnecting throughout, so this loop remains
// the single owner of recovery.
func (c *Client) finishReconnect(tp transport.Transporter, attempt int) error {
	lim := c.opts.rateLimiter
	if lim == nil {
		lim = ratelimit.NewTokenBucketLimiter(c.opts.rateLimit)
	}

	c.mu.Lock()
	c.transport = tp
	c.connSeq++
	c.serverVer = tp.ServerVersion()
	c.connTime = tp.ConnectionTime()
	c.limiter = lim
	// Reset the orderID gate for the new connection.
	c.orderIDReady = make(chan bool)
	c.dispatcher = dispatcher.NewMessageDispatcher(
		c.ctx,
		dispatcher.Channels{
			Ticks:           c.ticks,
			Orders:          c.orders,
			Bars:            c.bars,
			Errors:          c.errs,
			Positions:       c.positions,
			Account:         c.account,
			Portfolio:       c.portfolio,
			Executions:      c.executions,
			Commissions:     c.commissions,
			AccountSummary:  c.accountSummary,
			System:          c.system,
			Contracts:       c.contracts,
			FundamentalData: c.fundamentalData,
			SymbolSamples:   c.symbolSamples,
			PnL:             c.pnl,
			Depth:           c.depth,
			DepthExchanges:  c.depthExchanges,
			TickByTick:      c.tickByTick,
			HistoricalTicks: c.historicalTicks,
			OptionChains:    c.optionChains,
			HeadTimestamps:  c.headTimestamps,
			Histograms:      c.histograms,
			Schedules:       c.schedules,
			ScannerData:     c.scannerData,
			ScannerParams:   c.scannerParams,
			PositionsMulti:  c.positionsMulti,
			AccountMulti:    c.accountMulti,
			NewsBulletins:   c.newsBulletins,
			NewsProviders:   c.newsProviders,
			NewsArticles:    c.newsArticles,
			HistoricalNews:  c.historicalNews,
			TickNews:        c.tickNews,
			Wsh:             c.wsh,
			FA:              c.fa,
			SoftDollarTiers: c.softDollarTiers,
			FamilyCodes:     c.familyCodes,
			SmartComponents: c.smartComponents,
			MarketRules:     c.marketRules,
			DisplayGroups:   c.displayGroups,
			Verify:          c.verify,
		},
		c.serverVer,
		c.logger,
		dispatcher.Callbacks{
			OnNextOrderID:     c.setNextOrderID,
			OnManagedAccounts: c.setManagedAccounts,
		},
	)
	c.mu.Unlock()

	// Stamp connectedAt for 326 quick-disconnect detection.
	c.connectedAt.Store(time.Now().UnixNano())

	// Start dispatch loop for the new connection.
	c.wg.Add(1)
	go c.dispatchLoop()

	readyCtx, readyCancel := context.WithTimeout(c.ctx, c.opts.connectTimeout)
	readyErr := c.waitForReady(readyCtx)
	readyCancel()
	if readyErr != nil {
		// Abandon this transport; its dispatchLoop exits when the message
		// channel closes and skips spawning another reconnect loop because
		// the state is still Reconnecting.
		if closeErr := tp.Close(); closeErr != nil {
			c.logger.Warn("failed to close transport", "error", closeErr)
		}
		// The next attempt reuses a limiter supplied through options.
		if c.opts.rateLimiter == nil {
			lim.Close()
		}
		return fmt.Errorf("wait for ready: %w", readyErr)
	}

	c.logger.Info("reconnected and ready",
		"attempt", attempt,
		"server_version", tp.ServerVersion(),
		"next_order_id", c.nextOrderID.Load(),
	)

	c.emitSystem(event.System{
		Type:        event.SystemTypeReady,
		Message:     "reconnected and ready",
		NextOrderID: int(c.nextOrderID.Load()),
		Timestamp:   time.Now(),
	})

	return nil
}

// ---------------------------------------------------------------------------
// Internal: state management
// ---------------------------------------------------------------------------

func (c *Client) setState(s event.ConnState) {
	c.state.Store(s)
	if s == event.ConnStateConnected {
		c.connectedAt.Store(time.Now().UnixNano())
	}
}

// setNextOrderID records a NextValidID from the gateway. It only ever raises the
// counter: the gateway can send an ID that NextOrderID has already returned,
// because it has not received an order using that ID yet.
func (c *Client) setNextOrderID(id int) {
	for {
		cur := c.nextOrderID.Load()
		if int64(id) <= cur || c.nextOrderID.CompareAndSwap(cur, int64(id)) {
			break
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-c.orderIDReady:
		// Already signalled for this connection.
	default:
		close(c.orderIDReady)
	}
}

// ---------------------------------------------------------------------------
// Internal: channel helpers
// ---------------------------------------------------------------------------

// emitSystem sends a system event to the System channel.
// Non-blocking: drops the event if the channel buffer is full.
func (c *Client) emitSystem(evt event.System) {
	select {
	case c.system <- evt:
	default:
		c.logger.Debug("system event dropped (buffer full)",
			"type", evt.Type,
			"message", evt.Message,
		)
	}
}

// closeChannels closes all event channels exactly once. Callers doing
// `for range c.Ticks()` will unblock and exit their loops.
func (c *Client) closeChannels() {
	c.closeOnce.Do(func() {
		close(c.ticks)
		close(c.orders)
		close(c.bars)
		close(c.errs)
		close(c.positions)
		close(c.account)
		close(c.portfolio)
		close(c.executions)
		close(c.commissions)
		close(c.accountSummary)
		close(c.system)
		close(c.contracts)
		close(c.fundamentalData)
		close(c.symbolSamples)
		close(c.pnl)
		close(c.depth)
		close(c.depthExchanges)
		close(c.tickByTick)
		close(c.historicalTicks)
		close(c.optionChains)
		close(c.headTimestamps)
		close(c.histograms)
		close(c.schedules)
		close(c.scannerData)
		close(c.scannerParams)
		close(c.positionsMulti)
		close(c.accountMulti)
		close(c.newsBulletins)
		close(c.newsProviders)
		close(c.newsArticles)
		close(c.historicalNews)
		close(c.tickNews)
		close(c.wsh)
		close(c.fa)
		close(c.softDollarTiers)
		close(c.familyCodes)
		close(c.smartComponents)
		close(c.marketRules)
		close(c.displayGroups)
		close(c.verify)
	})
}
