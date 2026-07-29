package network

import (
	"context"
	"net"
	"sync"
	"sync/atomic"

	"github.com/liuqi0826/common/utils"
)

var (
	chanRegistryMu sync.Mutex
	chanRegistry   = map[string]*ChanListener{}
)

// ChanSocket 进程内双端 channel 伪连接。
type ChanSocket struct {
	buffer chan []byte
	peer   *ChanSocket
	active atomic.Bool
	done   chan struct{}
}

func newChanPair(buf int) (a, b *ChanSocket) {
	a = &ChanSocket{buffer: make(chan []byte, buf), done: make(chan struct{})}
	b = &ChanSocket{buffer: make(chan []byte, buf), done: make(chan struct{})}
	a.peer, b.peer = b, a
	a.active.Store(true)
	b.active.Store(true)
	return a, b
}

func (this *ChanSocket) Read() ([]byte, error) {
	if this == nil {
		return nil, ErrClosed
	}
	select {
	case <-this.done:
		return nil, ErrClosed
	case data, ok := <-this.buffer:
		if !ok {
			return nil, ErrClosed
		}
		return data, nil
	}
}

func (this *ChanSocket) Write(data []byte) error {
	if this == nil || !this.active.Load() || this.peer == nil || !this.peer.active.Load() {
		return ErrClosed
	}
	payload := append([]byte(nil), data...)
	select {
	case <-this.done:
		return ErrClosed
	case <-this.peer.done:
		return ErrClosed
	case this.peer.buffer <- payload:
		return nil
	default:
		return ErrBusy
	}
}

func (this *ChanSocket) Close() error {
	if this == nil || !this.active.CompareAndSwap(true, false) {
		return ErrClosed
	}
	close(this.done)
	close(this.buffer)
	return nil
}

func (this *ChanSocket) LocalAddr() net.Addr  { return chanAddr("local") }
func (this *ChanSocket) RemoteAddr() net.Addr { return chanAddr("remote") }

type chanAddr string

func (a chanAddr) Network() string { return "chan" }
func (a chanAddr) String() string  { return string(a) }

// DialChan 连接到同进程 ListenChan 注册的地址。
func DialChan(ctx context.Context, address string, opts DialOptions) (*Connector, error) {
	opts = normalizeDial(opts)
	if address == "" {
		return nil, ErrInvalidArgument
	}
	chanRegistryMu.Lock()
	ln, ok := chanRegistry[address]
	chanRegistryMu.Unlock()
	if !ok {
		return nil, utils.Wrap(ErrNotFound, "chan listener")
	}
	client, server := newChanPair(opts.ReadBuffer)
	select {
	case <-ctx.Done():
		_ = client.Close()
		_ = server.Close()
		return nil, utils.Wrap(ctx.Err(), "dial chan")
	case <-ln.done:
		_ = client.Close()
		_ = server.Close()
		return nil, ErrClosed
	case ln.pipe <- server:
	}
	c := &Connector{}
	if err := c.Constructor(client, opts.Logger, opts.HeartbeatInterval, opts.HeartbeatTimeout, opts.ReadBuffer); err != nil {
		return nil, err
	}
	if opts.Token != "" {
		if err := c.Send([]byte(opts.Token)); err != nil {
			_ = c.Close()
			return nil, err
		}
	}
	return c, nil
}

// ChanListener 进程内监听。
type ChanListener struct {
	address string
	opts    ListenOptions
	pipe    chan Socket
	accept  chan *Connector
	done    chan struct{}
	closed  atomic.Bool
}

// ListenChan 注册进程内地址（须唯一）。
func ListenChan(address string, opts ListenOptions) (*ChanListener, error) {
	opts = normalizeListen(opts)
	if address == "" {
		return nil, ErrInvalidArgument
	}
	l := &ChanListener{
		address: address,
		opts:    opts,
		pipe:    make(chan Socket, 64),
		accept:  make(chan *Connector, 64),
		done:    make(chan struct{}),
	}
	chanRegistryMu.Lock()
	if _, ok := chanRegistry[address]; ok {
		chanRegistryMu.Unlock()
		return nil, utils.Wrap(ErrBusy, "chan address occupied")
	}
	chanRegistry[address] = l
	chanRegistryMu.Unlock()
	go l.serve()
	return l, nil
}

func (this *ChanListener) serve() {
	for {
		select {
		case <-this.done:
			return
		case sock, ok := <-this.pipe:
			if !ok {
				return
			}
			c := &Connector{}
			if err := c.Constructor(sock, this.opts.Logger, this.opts.HeartbeatInterval, this.opts.HeartbeatTimeout, this.opts.ReadBuffer); err != nil {
				_ = sock.Close()
				continue
			}
			select {
			case <-this.done:
				_ = c.Close()
			case this.accept <- c:
			}
		}
	}
}

func (this *ChanListener) Accept(ctx context.Context) (*Connector, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return waitAccept(ctx, this.accept, this.done)
}

func (this *ChanListener) Close() error {
	if !this.closed.CompareAndSwap(false, true) {
		return ErrClosed
	}
	chanRegistryMu.Lock()
	delete(chanRegistry, this.address)
	chanRegistryMu.Unlock()
	close(this.done)
	return nil
}

func (this *ChanListener) Addr() net.Addr { return chanAddr(this.address) }

var (
	_ Socket   = (*ChanSocket)(nil)
	_ Listener = (*ChanListener)(nil)
)
