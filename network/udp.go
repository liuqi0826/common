package network

import (
	"context"
	"net"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/liuqi0826/common/utils"
)

// UDPSocket UDP 数据报会话。
type UDPSocket struct {
	conn    *net.UDPConn
	remote  *net.UDPAddr
	active  atomic.Bool
	done    chan struct{}
	readCh  chan []byte
	writeMu sync.Mutex
	mu      sync.Mutex
}

func newUDPSocket(conn *net.UDPConn, remote *net.UDPAddr, readBuf, writeBuf int) *UDPSocket {
	_ = writeBuf
	s := &UDPSocket{
		conn:   conn,
		remote: remote,
		done:   make(chan struct{}),
		readCh: make(chan []byte, readBuf),
	}
	s.active.Store(true)
	go s.readLoop()
	return s
}

func (this *UDPSocket) Read() ([]byte, error) {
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

func (this *UDPSocket) Write(data []byte) error {
	if this == nil || !this.active.Load() {
		return ErrClosed
	}
	this.writeMu.Lock()
	defer this.writeMu.Unlock()
	if !this.active.Load() {
		return ErrClosed
	}
	this.mu.Lock()
	remote := this.remote
	this.mu.Unlock()

	var err error
	if remote != nil {
		// Listen 侧用 WriteTo；Dial 侧 conn 已 connect，只能用 Write
		if isConnectedUDP(this.conn) {
			_, err = this.conn.Write(data)
		} else {
			_, err = this.conn.WriteToUDP(data, remote)
		}
	} else {
		return ErrNotConnected
	}
	if err != nil {
		_ = this.Close()
		return err
	}
	return nil
}

func isConnectedUDP(c *net.UDPConn) bool {
	// 已 Dial 的 UDPConn RemoteAddr 非 nil 且写时不能用 WriteTo
	ra := c.RemoteAddr()
	return ra != nil
}

func (this *UDPSocket) Close() error {
	if this == nil || !this.active.CompareAndSwap(true, false) {
		return ErrClosed
	}
	close(this.done)
	return this.conn.Close()
}

func (this *UDPSocket) LocalAddr() net.Addr {
	if this == nil || this.conn == nil {
		return nil
	}
	return this.conn.LocalAddr()
}

func (this *UDPSocket) RemoteAddr() net.Addr {
	if this == nil {
		return nil
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.remote != nil {
		return this.remote
	}
	return nil
}

func (this *UDPSocket) readLoop() {
	defer close(this.readCh)
	buf := make([]byte, 64*1024)
	for this.active.Load() {
		n, addr, err := this.conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		this.mu.Lock()
		if this.remote != nil && this.remote.String() != addr.String() {
			this.mu.Unlock()
			continue
		}
		if this.remote == nil {
			this.remote = addr
		}
		this.mu.Unlock()
		if n == 0 {
			continue
		}
		msg := append([]byte(nil), buf[:n]...)
		select {
		case <-this.done:
			return
		case this.readCh <- msg:
		}
	}
}

// DialUDP 握手：向监听地址发 token（空则 " "），接收 "host:port" 后连会话端口。
func DialUDP(ctx context.Context, address string, opts DialOptions) (*Connector, error) {
	opts = normalizeDial(opts)
	if ctx == nil {
		ctx = context.Background()
	}
	dctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	raddr, err := resolveUDPAddr(address)
	if err != nil {
		return nil, err
	}
	conn, err := net.DialUDP("udp", nil, raddr)
	if err != nil {
		return nil, utils.Wrap(err, "dial udp")
	}
	token := opts.Token
	if token == "" {
		token = " "
	}
	_ = conn.SetDeadline(deadlineOf(dctx))
	if _, err := conn.Write([]byte(token)); err != nil {
		closeQuiet(conn)
		return nil, utils.Wrap(err, "udp handshake write")
	}
	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	closeQuiet(conn)
	if err != nil {
		return nil, utils.Wrap(err, "udp handshake read")
	}
	sessionAddr, err := resolveUDPAddr(string(buf[:n]))
	if err != nil {
		return nil, err
	}
	sess, err := net.DialUDP("udp", nil, sessionAddr)
	if err != nil {
		return nil, utils.Wrap(err, "udp session dial")
	}
	// DialUDP 绑定了 remote；用 Write 而非 WriteTo，remote 取自 Dial
	sock := newUDPSocket(sess, sessionAddr, opts.ReadBuffer, opts.WriteBuffer)
	c := &Connector{}
	if err := c.Constructor(sock, opts.Logger, opts.HeartbeatInterval, opts.HeartbeatTimeout, opts.ReadBuffer); err != nil {
		return nil, err
	}
	return c, nil
}

// UDPListener UDP 握手监听。
type UDPListener struct {
	conn   *net.UDPConn
	opts   ListenOptions
	accept chan *Connector
	done   chan struct{}
	closed atomic.Bool
	mu     sync.Mutex
	port   int
	addr   net.Addr
}

// ListenUDP 监听 UDP 握手口。
func ListenUDP(address string, opts ListenOptions) (*UDPListener, error) {
	opts = normalizeListen(opts)
	addr, err := resolveUDPAddr(address)
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return nil, utils.Wrap(err, "listen udp")
	}
	l := &UDPListener{
		conn:   conn,
		opts:   opts,
		accept: make(chan *Connector, 64),
		done:   make(chan struct{}),
		port:   opts.UDPPortMin - 1,
		addr:   conn.LocalAddr(),
	}
	go l.serve()
	return l, nil
}

func (this *UDPListener) serve() {
	buf := make([]byte, 2048)
	for {
		n, remote, err := this.conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		token := append([]byte(nil), buf[:n]...)
		if this.opts.VerifyUDP != nil && !this.opts.VerifyUDP(remote.String(), token) {
			continue
		}
		go this.openSession(remote)
	}
}

func (this *UDPListener) openSession(remote *net.UDPAddr) {
	la := this.conn.LocalAddr().(*net.UDPAddr)
	host := la.IP.String()
	if la.IP.IsUnspecified() {
		host = "127.0.0.1"
	}
	var sess *net.UDPConn
	var local *net.UDPAddr
	this.mu.Lock()
	for try := 0; try < this.opts.UDPPortMax-this.opts.UDPPortMin+1; try++ {
		this.port++
		if this.port > this.opts.UDPPortMax {
			this.port = this.opts.UDPPortMin
		}
		a, err := net.ResolveUDPAddr("udp", net.JoinHostPort(host, strconv.Itoa(this.port)))
		if err != nil {
			continue
		}
		c, err := net.ListenUDP("udp", a)
		if err != nil {
			continue
		}
		sess = c
		local = a
		break
	}
	this.mu.Unlock()
	if sess == nil {
		return
	}
	if _, err := this.conn.WriteToUDP([]byte(local.String()), remote); err != nil {
		closeQuiet(sess)
		return
	}
	sock := newUDPSocket(sess, nil, this.opts.ReadBuffer, this.opts.WriteBuffer)
	c := &Connector{}
	if err := c.Constructor(sock, this.opts.Logger, this.opts.HeartbeatInterval, this.opts.HeartbeatTimeout, this.opts.ReadBuffer); err != nil {
		closeQuiet(sess)
		return
	}
	select {
	case <-this.done:
		_ = c.Close()
	case this.accept <- c:
	}
}

func (this *UDPListener) Accept(ctx context.Context) (*Connector, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return waitAccept(ctx, this.accept, this.done)
}

func (this *UDPListener) Close() error {
	if !this.closed.CompareAndSwap(false, true) {
		return ErrClosed
	}
	close(this.done)
	return this.conn.Close()
}

func (this *UDPListener) Addr() net.Addr { return this.addr }

var (
	_ Socket   = (*UDPSocket)(nil)
	_ Listener = (*UDPListener)(nil)
)
