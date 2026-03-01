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

	ticks          chan event.Tick
	orders         chan event.Order
	bars           chan event.Bar
	errs           chan event.IBError
	positions      chan event.Position
	account        chan event.Account
	portfolio      chan event.Portfolio
	executions     chan event.Execution
	commissions    chan event.Commission
	accountSummary chan event.AccountSummary
	system         chan event.System
	contracts      chan event.ContractDetails

	// --- State ---

	state     atomic.Value // event.ConnState
	serverVer int          // Negotiated protocol version.
	connTime  string       // Server-reported connection time.

	managedAccounts []string

	nextReqID    atomic.Int64 // Monotonically increasing request IDs.
	nextOrderID  atomic.Int64 // Next valid order ID from IB.
	orderIDReady chan bool    // Closed when first NextValidID is received.
	orderIDOnce  sync.Once    // Ensures orderIDReady is closed exactly once.

	// --- Lifecycle ---

	ctx    context.Context    // Scoped to the client's lifetime.
	cancel context.CancelFunc // Cancels ctx, triggering shutdown.
	wg     sync.WaitGroup     // Tracks all client-owned goroutines.

	mu sync.RWMutex // Guards transport and dispatcher during reconnection.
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
		ticks:          make(chan event.Tick, cfg.tickBufSize),
		orders:         make(chan event.Order, cfg.orderBufSize),
		bars:           make(chan event.Bar, cfg.barBufSize),
		errs:           make(chan event.IBError, cfg.errorBufSize),
		positions:      make(chan event.Position, cfg.positionBufSize),
		account:        make(chan event.Account, cfg.accountBufSize),
		system:         make(chan event.System, cfg.systemBufSize),
		contracts:      make(chan event.ContractDetails, cfg.contractBufSize),
		portfolio:      make(chan event.Portfolio, cfg.portfolioBufSize),
		executions:     make(chan event.Execution, cfg.executionBufSize),
		commissions:    make(chan event.Commission, cfg.commissionBufSize),
		accountSummary: make(chan event.AccountSummary, cfg.accountSummaryBufSize),
		orderIDReady:   make(chan bool),

		ctx:    ctx,
		cancel: cancel,
	}

	c.state.Store(event.ConnStateDisconnected)
	c.nextReqID.Store(1)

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
func (c *Client) Connect(ctx context.Context) error {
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

	c.logger.Info("connecting",
		"host", c.opts.host,
		"port", c.opts.port,
		"client_id", c.opts.clientID,
	)

	// --- Step 1: Create and connect the transport layer. ---
	tp := c.opts.transporter
	if tp == nil {
		tp = transport.NewTCP(c.opts.host, c.opts.port, c.opts.clientID, c.logger)
	}
	if err := tp.Connect(ctx); err != nil {
		c.setState(event.ConnStateDisconnected)
		return fmt.Errorf("ibgo: connect: %w", err)
	}

	c.mu.Lock()
	c.transport = tp
	c.serverVer = tp.ServerVersion()
	c.connTime = tp.ConnectionTime()
	c.mu.Unlock()

	c.setState(event.ConnStateConnected)

	c.logger.Info("handshake complete",
		"server_version", c.serverVer,
		"connection_time", c.connTime,
	)

	// --- Step 2: Set/Create the rate limiter. ---
	c.limiter = c.opts.rateLimiter
	if c.limiter == nil {
		c.limiter = ratelimit.NewTokenBucketLimiter(c.opts.rateLimit)
	}

	// --- Step 3: Create the dispatcher. ---
	c.mu.Lock()
	c.dispatcher = dispatcher.NewMessageDispatcher(
		dispatcher.Channels{
			Ticks:          c.ticks,
			Orders:         c.orders,
			Bars:           c.bars,
			Errors:         c.errs,
			Positions:      c.positions,
			Account:        c.account,
			Portfolio:      c.portfolio,
			Executions:     c.executions,
			Commissions:    c.commissions,
			AccountSummary: c.accountSummary,
			System:         c.system,
			Contracts:      c.contracts,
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
		if err := c.transport.Close(); err != nil {
			c.logger.Warn("failed to close transport", "error", err)
		}
		c.limiter.Close()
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
// Disconnect is safe to call multiple times.
func (c *Client) Disconnect() {
	if c.State() == event.ConnStateDisconnected {
		return
	}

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

	select {
	case <-done:
		// Clean exit.
	case <-time.After(c.opts.shutdownTimeout):
		c.logger.Warn("shutdown timeout exceeded, forcing close",
			"timeout", c.opts.shutdownTimeout,
		)
	}

	// Stop the rate limiter.
	if lim != nil {
		lim.Close()
	}

	// Close all event channels. Consumers doing `range` will unblock.
	c.closeChannels()

	// Emit final system event before closing.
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
	// Check connection state.
	if c.State() != event.ConnStateReady {
		return ErrNotConnected
	}

	// Rate limit.
	if err := c.limiter.Wait(ctx); err != nil {
		return fmt.Errorf("ibgo: rate limit: %w", err)
	}

	// Send through transport.
	c.mu.RLock()
	tp := c.transport
	c.mu.RUnlock()

	if tp == nil {
		return ErrNotConnected
	}

	if err := tp.Send(data); err != nil {
		return fmt.Errorf("ibgo: send: %w", err)
	}

	return nil
}

// ---------------------------------------------------------------------------
// Internal: goroutines
// ---------------------------------------------------------------------------

// dispatchLoop reads raw messages from the transport and routes them
// through the dispatcher to the typed event channels.
//
// This runs as a single goroutine — no locks needed inside the
// dispatcher itself. If parsing is slow, the transport's read buffer
// absorbs the backpressure.
func (c *Client) dispatchLoop() {
	defer c.wg.Done()

	c.mu.RLock()
	tp := c.transport
	disp := c.dispatcher
	c.mu.RUnlock()

	if tp == nil || disp == nil {
		return
	}

	msgs := tp.Messages()

	for {
		select {
		case <-c.ctx.Done():
			return

		case data, ok := <-msgs:
			if !ok {
				// Transport closed the channel — connection lost.
				c.handleConnectionLost()
				return
			}

			disp.Dispatch(data)
		}
	}
}

// ---------------------------------------------------------------------------
// Internal: connection helpers
// ---------------------------------------------------------------------------

// waitForReady blocks until the first NextValidID is received on the
// system channel, which indicates IB Gateway is fully ready.
func (c *Client) waitForReady(ctx context.Context) error {
	select {
	case <-c.orderIDReady:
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
// the reconnection loop.
func (c *Client) handleConnectionLost() {
	c.logger.Warn("connection lost")

	c.emitSystem(event.System{
		Type:      event.SystemTypeDisconnected,
		Message:   "connection lost",
		Timestamp: time.Now(),
	})

	if c.opts.autoReconnect {
		c.setState(event.ConnStateReconnecting)
		c.wg.Add(1)
		go c.reconnectLoop()
	} else {
		c.setState(event.ConnStateDisconnected)
	}
}

// reconnectLoop attempts to re-establish the connection with
// exponential backoff.
func (c *Client) reconnectLoop() {
	defer c.wg.Done()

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
			tp = transport.NewTCP(c.opts.host, c.opts.port, c.opts.clientID, c.logger)
		}
		err := tp.Connect(attemptCtx)
		attemptCancel()
		if err == nil {
			// Reconnected successfully.
			c.mu.Lock()
			c.transport = tp
			c.serverVer = tp.ServerVersion()
			c.connTime = tp.ConnectionTime()
			c.dispatcher = dispatcher.NewMessageDispatcher(
				dispatcher.Channels{
					Ticks:          c.ticks,
					Orders:         c.orders,
					Bars:           c.bars,
					Errors:         c.errs,
					Positions:      c.positions,
					Account:        c.account,
					Portfolio:      c.portfolio,
					Executions:     c.executions,
					Commissions:    c.commissions,
					AccountSummary: c.accountSummary,
					System:         c.system,
					Contracts:      c.contracts,
				},
				c.serverVer,
				c.logger,
				dispatcher.Callbacks{
					OnNextOrderID:     c.setNextOrderID,
					OnManagedAccounts: c.setManagedAccounts,
				},
			)
			c.mu.Unlock()

			// Reset the orderID gate for the new connection.
			c.orderIDReady = make(chan bool)
			c.orderIDOnce = sync.Once{}

			c.setState(event.ConnStateConnected)
			c.limiter = c.opts.rateLimiter
			if c.limiter == nil {
				c.limiter = ratelimit.NewTokenBucketLimiter(c.opts.rateLimit)
			}

			// Start dispatch loop for the new connection.
			c.wg.Add(1)
			go c.dispatchLoop()

			c.logger.Info("reconnected",
				"attempt", attempt,
				"server_version", c.serverVer,
			)

			return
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

// ---------------------------------------------------------------------------
// Internal: state management
// ---------------------------------------------------------------------------

func (c *Client) setState(s event.ConnState) {
	c.state.Store(s)
}

func (c *Client) setNextOrderID(id int) {
	c.nextOrderID.Store(int64(id))
	c.orderIDOnce.Do(func() {
		close(c.orderIDReady)
	})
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

// closeChannels closes all event channels. Must only be called once
// during Disconnect(). Callers doing `for range c.Ticks()` will
// unblock and exit their loops.
func (c *Client) closeChannels() {
	safeClose := func(ch interface{}) {
		defer func() {
			err := recover()
			if err != nil {
				c.logger.Warn("failed to close channel", "error", err)
			}
		}() // No-op if already closed.
		switch v := ch.(type) {
		case chan event.Tick:
			close(v)
		case chan event.Order:
			close(v)
		case chan event.Bar:
			close(v)
		case chan event.IBError:
			close(v)
		case chan event.Position:
			close(v)
		case chan event.Account:
			close(v)
		case chan event.System:
			close(v)
		case chan event.ContractDetails:
			close(v)
		case chan event.Portfolio:
			close(v)
		case chan event.Execution:
			close(v)
		case chan event.Commission:
			close(v)
		case chan event.AccountSummary:
			close(v)
		}
	}

	safeClose(c.ticks)
	safeClose(c.orders)
	safeClose(c.bars)
	safeClose(c.errs)
	safeClose(c.positions)
	safeClose(c.account)
	safeClose(c.system)
	safeClose(c.contracts)
}
