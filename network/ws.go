package network

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/liuqi0826/common/utils"
)

// WSocket WebSocket 二进制消息。
type WSocket struct {
	conn    *websocket.Conn
	active  atomic.Bool
	done    chan struct{}
	readCh  chan []byte
	writeMu sync.Mutex
}

func newWSocket(conn *websocket.Conn, readBuf, writeBuf int) *WSocket {
	_ = writeBuf
	s := &WSocket{
		conn:   conn,
		done:   make(chan struct{}),
		readCh: make(chan []byte, readBuf),
	}
	s.active.Store(true)
	go s.readLoop()
	return s
}

func (this *WSocket) Read() ([]byte, error) {
	if this == nil {
		return nil, ErrClosed
	}
	select {
	case <-this.done:
		return nil, ErrClosed
	case data, ok := <-this.readCh:
		if !ok {
			return nil, ErrClosed
		}
		return data, nil
	}
}

func (this *WSocket) Write(data []byte) error {
	if this == nil || !this.active.Load() {
		return ErrClosed
	}
	this.writeMu.Lock()
	defer this.writeMu.Unlock()
	if !this.active.Load() {
		return ErrClosed
	}
	if err := this.conn.WriteMessage(websocket.BinaryMessage, data); err != nil {
		_ = this.Close()
		return err
	}
	return nil
}

func (this *WSocket) Close() error {
	if this == nil || !this.active.CompareAndSwap(true, false) {
		return ErrClosed
	}
	close(this.done)
	return this.conn.Close()
}

func (this *WSocket) LocalAddr() net.Addr {
	if this == nil || this.conn == nil {
		return nil
	}
	return this.conn.LocalAddr()
}

func (this *WSocket) RemoteAddr() net.Addr {
	if this == nil || this.conn == nil {
		return nil
	}
	return this.conn.RemoteAddr()
}

func (this *WSocket) readLoop() {
	defer close(this.readCh)
	for this.active.Load() {
		_, data, err := this.conn.ReadMessage()
		if err != nil {
			return
		}
		msg := append([]byte(nil), data...)
		select {
		case <-this.done:
			return
		case this.readCh <- msg:
		}
	}
}

// DialWS 连接 WebSocket。Token 写入 URL query 参数 token。
func DialWS(ctx context.Context, rawURL string, opts DialOptions) (*Connector, error) {
	opts = normalizeDial(opts)
	if ctx == nil {
		ctx = context.Background()
	}
	u, err := appendQueryToken(rawURL, opts.Token)
	if err != nil {
		return nil, err
	}
	dialer := websocket.Dialer{
		HandshakeTimeout: opts.Timeout,
		TLSClientConfig:  opts.TLS,
	}
	conn, _, err := dialer.DialContext(ctx, u, nil)
	if err != nil {
		return nil, utils.Wrap(err, "dial ws")
	}
	sock := newWSocket(conn, opts.ReadBuffer, opts.WriteBuffer)
	c := &Connector{}
	if err := c.Constructor(sock, opts.Logger, opts.HeartbeatInterval, opts.HeartbeatTimeout, opts.ReadBuffer); err != nil {
		return nil, err
	}
	return c, nil
}

// WSListener 独立 http.Server 的 WebSocket 监听。
type WSListener struct {
	server   *http.Server
	upgrader websocket.Upgrader
	opts     ListenOptions
	accept   chan *Connector
	done     chan struct{}
	closed   atomic.Bool
	addr     net.Addr
	ln       net.Listener
}

// ListenWS 在 address 上提供 path 的 WebSocket。
func ListenWS(address string, opts ListenOptions) (*WSListener, error) {
	opts = normalizeListen(opts)
	checkOrigin := opts.CheckOrigin
	if checkOrigin == nil {
		checkOrigin = func(r *http.Request) bool {
			o := r.Header.Get("Origin")
			if o == "" {
				return true
			}
			return r.Host != "" && (o == "http://"+r.Host || o == "https://"+r.Host)
		}
	}
	l := &WSListener{
		opts:   opts,
		accept: make(chan *Connector, 64),
		done:   make(chan struct{}),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin:     checkOrigin,
		},
	}
	mux := http.NewServeMux()
	mux.HandleFunc(opts.Path, l.serveWS)

	var ln net.Listener
	var err error
	if opts.TLS != nil || (opts.CertFile != "" && opts.KeyFile != "") {
		cfg := opts.TLS
		if cfg == nil {
			cert, e := tls.LoadX509KeyPair(opts.CertFile, opts.KeyFile)
			if e != nil {
				return nil, utils.Wrap(e, "load tls cert")
			}
			cfg = &tls.Config{Certificates: []tls.Certificate{cert}}
		}
		ln, err = tls.Listen("tcp", address, cfg)
	} else {
		ln, err = net.Listen("tcp", address)
	}
	if err != nil {
		return nil, utils.Wrap(err, "listen ws")
	}
	l.ln = ln
	l.addr = ln.Addr()
	l.server = &http.Server{Handler: mux}
	go func() { _ = l.server.Serve(ln) }()
	return l, nil
}

func (this *WSListener) serveWS(w http.ResponseWriter, r *http.Request) {
	if this.opts.VerifyHTTP != nil && !this.opts.VerifyHTTP(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	ws, err := this.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	sock := newWSocket(ws, this.opts.ReadBuffer, this.opts.WriteBuffer)
	c := &Connector{}
	if err := c.Constructor(sock, this.opts.Logger, this.opts.HeartbeatInterval, this.opts.HeartbeatTimeout, this.opts.ReadBuffer); err != nil {
		_ = ws.Close()
		return
	}
	select {
	case <-this.done:
		_ = c.Close()
	case this.accept <- c:
	}
}

func (this *WSListener) Accept(ctx context.Context) (*Connector, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return waitAccept(ctx, this.accept, this.done)
}

func (this *WSListener) Close() error {
	if !this.closed.CompareAndSwap(false, true) {
		return ErrClosed
	}
	close(this.done)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return this.server.Shutdown(ctx)
}

func (this *WSListener) Addr() net.Addr { return this.addr }

var (
	_ Socket   = (*WSocket)(nil)
	_ Listener = (*WSListener)(nil)
)
