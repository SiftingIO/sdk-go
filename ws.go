package siftingio

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// WSProduct is a subscribable product channel.
type WSProduct string

const (
	ProductCEX WSProduct = "cex"
	ProductDEX WSProduct = "dex"
	ProductFX  WSProduct = "fx"
	ProductUS  WSProduct = "us"
	ProductTVL WSProduct = "tvl"
)

// Tick is a price update frame. Fields mirror the REST live shapes.
type Tick struct {
	Symbol  string `json:"s"`
	Price   string `json:"p,omitempty"`
	Size    string `json:"P,omitempty"`
	Bid     string `json:"b,omitempty"`
	BidSize string `json:"B,omitempty"`
	Ask     string `json:"a,omitempty"`
	AskSize string `json:"A,omitempty"`
	Time    int64  `json:"t"`
	Class   string `json:"class,omitempty"`
}

// TVLUpdate is a TVL update frame for a DEX pool.
type TVLUpdate struct {
	Symbol   string `json:"s"`
	USD      string `json:"usd"`
	Reserve0 string `json:"r0"`
	Reserve1 string `json:"r1"`
	Pools    int    `json:"n"`
	Time     int64  `json:"t"`
}

// WSError is a server-side error frame.
type WSError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Limit   int    `json:"limit,omitempty"`
}

// SocketOption configures a Socket.
type SocketOption func(*Socket)

// WithAutoReconnect toggles automatic reconnection (default true).
func WithAutoReconnect(enabled bool) SocketOption {
	return func(s *Socket) { s.autoReconnect = enabled }
}

// Socket is a typed, auto-reconnecting WebSocket client for the live stream.
// Register handlers, call Connect, then Subscribe. Subscriptions are tracked
// and replayed on reconnect. Handlers run on the read goroutine; keep them
// quick or hand off to your own workers.
type Socket struct {
	client        *Client
	autoReconnect bool

	mu     sync.Mutex
	conn   *websocket.Conn
	subs   map[WSProduct]map[string]struct{}
	cancel context.CancelFunc
	closed bool
	wg     sync.WaitGroup

	onTick      []func(*Tick)
	onTVL       []func(*TVLUpdate)
	onError     []func(*WSError)
	onAck       []func(json.RawMessage)
	onPong      []func()
	onOpen      []func()
	onClose     []func()
	onReconnect []func(attempt int)
	onMessage   []func(json.RawMessage)
}

// WS creates a live WebSocket client bound to this client's key and WS URL.
func (c *Client) WS(opts ...SocketOption) *Socket {
	s := &Socket{
		client:        c,
		autoReconnect: true,
		subs:          map[WSProduct]map[string]struct{}{},
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

// Handler registration. Each returns the Socket for chaining.

func (s *Socket) OnTick(f func(*Tick)) *Socket {
	s.add(func() { s.onTick = append(s.onTick, f) })
	return s
}
func (s *Socket) OnTVL(f func(*TVLUpdate)) *Socket {
	s.add(func() { s.onTVL = append(s.onTVL, f) })
	return s
}
func (s *Socket) OnError(f func(*WSError)) *Socket {
	s.add(func() { s.onError = append(s.onError, f) })
	return s
}
func (s *Socket) OnAck(f func(json.RawMessage)) *Socket {
	s.add(func() { s.onAck = append(s.onAck, f) })
	return s
}
func (s *Socket) OnPong(f func()) *Socket { s.add(func() { s.onPong = append(s.onPong, f) }); return s }
func (s *Socket) OnOpen(f func()) *Socket { s.add(func() { s.onOpen = append(s.onOpen, f) }); return s }
func (s *Socket) OnClose(f func()) *Socket {
	s.add(func() { s.onClose = append(s.onClose, f) })
	return s
}
func (s *Socket) OnReconnect(f func(int)) *Socket {
	s.add(func() { s.onReconnect = append(s.onReconnect, f) })
	return s
}
func (s *Socket) OnMessage(f func(json.RawMessage)) *Socket {
	s.add(func() { s.onMessage = append(s.onMessage, f) })
	return s
}

func (s *Socket) add(f func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f()
}

// Connect dials the server and starts the read/reconnect loop. It returns once
// the first connection is established (or fails).
func (s *Socket) Connect(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	s.cancel = cancel
	s.closed = false
	s.mu.Unlock()

	first := make(chan error, 1)
	s.wg.Add(1)
	go s.run(runCtx, first)
	return <-first
}

// Close stops the socket and any reconnection.
func (s *Socket) Close() error {
	s.mu.Lock()
	s.closed = true
	cancel := s.cancel
	conn := s.conn
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if conn != nil {
		_ = conn.Close(websocket.StatusNormalClosure, "client closed")
	}
	s.wg.Wait()
	return nil
}

// Connected reports whether the socket currently has an open connection.
func (s *Socket) Connected() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn != nil && !s.closed
}

// Subscribe subscribes to symbols on a product channel. Safe to call before
// Connect or while disconnected — the request is tracked and (re)sent on open.
func (s *Socket) Subscribe(ctx context.Context, product WSProduct, symbols ...string) error {
	s.mu.Lock()
	set := s.subs[product]
	if set == nil {
		set = map[string]struct{}{}
		s.subs[product] = set
	}
	for _, sym := range symbols {
		set[sym] = struct{}{}
	}
	conn := s.conn
	s.mu.Unlock()
	if conn != nil {
		return s.send(ctx, conn, map[string]any{"op": "subscribe", "product": product, "symbols": symbols})
	}
	return nil
}

// Unsubscribe removes symbols from a product channel.
func (s *Socket) Unsubscribe(ctx context.Context, product WSProduct, symbols ...string) error {
	s.mu.Lock()
	if set := s.subs[product]; set != nil {
		for _, sym := range symbols {
			delete(set, sym)
		}
		if len(set) == 0 {
			delete(s.subs, product)
		}
	}
	conn := s.conn
	s.mu.Unlock()
	if conn != nil {
		return s.send(ctx, conn, map[string]any{"op": "unsubscribe", "product": product, "symbols": symbols})
	}
	return nil
}

// Ping sends an application-level ping; the server replies with a pong frame.
func (s *Socket) Ping(ctx context.Context) error {
	s.mu.Lock()
	conn := s.conn
	s.mu.Unlock()
	if conn == nil {
		return nil
	}
	return s.send(ctx, conn, map[string]any{"op": "ping"})
}

func (s *Socket) run(ctx context.Context, first chan error) {
	defer s.wg.Done()
	signaled := false
	signal := func(err error) {
		if !signaled {
			signaled = true
			first <- err
		}
	}

	attempt := 0
	for {
		if ctx.Err() != nil {
			signal(ctx.Err())
			return
		}

		wsURL, err := s.client.wsURLWithKey(ctx)
		if err != nil {
			signal(err)
			return
		}
		conn, _, err := websocket.Dial(ctx, wsURL, nil)
		if err != nil {
			if !signaled {
				// Initial connect failed — report it and stop.
				signal(err)
				return
			}
			attempt++
			s.emitReconnect(attempt)
			if !s.sleep(ctx, attempt) {
				return
			}
			continue
		}

		conn.SetReadLimit(1 << 20)
		s.mu.Lock()
		s.conn = conn
		s.mu.Unlock()
		attempt = 0
		signal(nil)
		s.flushSubs(ctx, conn)
		s.emit(s.openHandlers())

		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				break
			}
			s.handle(data)
		}

		s.mu.Lock()
		s.conn = nil
		closed := s.closed
		s.mu.Unlock()
		s.emit(s.closeHandlers())

		if closed || !s.autoReconnect || ctx.Err() != nil {
			return
		}
		attempt++
		s.emitReconnect(attempt)
		if !s.sleep(ctx, attempt) {
			return
		}
	}
}

// sleep waits for the backoff or until ctx is done; returns false if cancelled.
func (s *Socket) sleep(ctx context.Context, attempt int) bool {
	delay := time.Duration(math.Min(30_000, 500*math.Pow(2, float64(attempt-1)))) * time.Millisecond
	select {
	case <-ctx.Done():
		return false
	case <-time.After(delay):
		return true
	}
}

func (s *Socket) flushSubs(ctx context.Context, conn *websocket.Conn) {
	s.mu.Lock()
	snapshot := make(map[WSProduct][]string, len(s.subs))
	for product, set := range s.subs {
		syms := make([]string, 0, len(set))
		for sym := range set {
			syms = append(syms, sym)
		}
		snapshot[product] = syms
	}
	s.mu.Unlock()
	for product, syms := range snapshot {
		if len(syms) > 0 {
			_ = s.send(ctx, conn, map[string]any{"op": "subscribe", "product": product, "symbols": syms})
		}
	}
}

func (s *Socket) send(ctx context.Context, conn *websocket.Conn, payload map[string]any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return conn.Write(ctx, websocket.MessageText, data)
}

func (s *Socket) handle(data []byte) {
	raw := json.RawMessage(append([]byte(nil), data...))
	for _, f := range s.snapshotMsg() {
		f(raw)
	}

	var probe struct {
		F string `json:"f"`
	}
	if json.Unmarshal(data, &probe) != nil {
		return
	}
	switch probe.F {
	case "tick":
		var t Tick
		if json.Unmarshal(data, &t) == nil {
			for _, f := range s.snapshotTick() {
				f(&t)
			}
		}
	case "tvl":
		var v TVLUpdate
		if json.Unmarshal(data, &v) == nil {
			for _, f := range s.snapshotTVL() {
				f(&v)
			}
		}
	case "error":
		var e WSError
		if json.Unmarshal(data, &e) == nil {
			for _, f := range s.snapshotErr() {
				f(&e)
			}
		}
	case "ack":
		for _, f := range s.snapshotAck() {
			f(raw)
		}
	case "pong":
		for _, f := range s.snapshotPong() {
			f()
		}
	}
}

// Snapshot helpers copy handler slices under the lock so dispatch happens
// without holding it (and a handler that registers more handlers can't deadlock).

func (s *Socket) snapshotTick() []func(*Tick) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]func(*Tick){}, s.onTick...)
}

func (s *Socket) snapshotTVL() []func(*TVLUpdate) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]func(*TVLUpdate){}, s.onTVL...)
}

func (s *Socket) snapshotErr() []func(*WSError) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]func(*WSError){}, s.onError...)
}

func (s *Socket) snapshotAck() []func(json.RawMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]func(json.RawMessage){}, s.onAck...)
}

func (s *Socket) snapshotPong() []func() {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]func(){}, s.onPong...)
}

func (s *Socket) snapshotMsg() []func(json.RawMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]func(json.RawMessage){}, s.onMessage...)
}

func (s *Socket) openHandlers() []func() {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]func(){}, s.onOpen...)
}

func (s *Socket) closeHandlers() []func() {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]func(){}, s.onClose...)
}

func (s *Socket) emit(handlers []func()) {
	for _, f := range handlers {
		f()
	}
}

func (s *Socket) emitReconnect(attempt int) {
	s.mu.Lock()
	hs := append([]func(int){}, s.onReconnect...)
	s.mu.Unlock()
	for _, f := range hs {
		f(attempt)
	}
}

func (c *Client) wsURLWithKey(ctx context.Context) (string, error) {
	key, err := c.resolveKey(ctx)
	if err != nil {
		return "", err
	}
	if key == "" {
		return c.wsURL, nil
	}
	sep := "?"
	if strings.Contains(c.wsURL, "?") {
		sep = "&"
	}
	return c.wsURL + sep + "key=" + url.QueryEscape(key), nil
}
