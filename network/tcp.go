package network

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/liuqi0826/common/utils"
)

// TCPSocket 基于 net.Conn 的消息 Socket。
type TCPSocket struct {
	conn    net.Conn
	frame   FrameMode
	active  atomic.Bool
	done    chan struct{}
	readCh  chan []byte
	writeMu sync.Mutex
}

// RawFrame 表示该 TCP 连接使用原始字节流，读取结果没有消息边界。
func (this *TCPSocket) RawFrame() bool {
	return this != nil && this.frame == FrameRaw
}

func newTCPSocket(conn net.Conn, frame FrameMode, readBuf, writeBuf int) *TCPSocket {
	_ = writeBuf
	s := &TCPSocket{
		conn:   conn,
		frame:  frame,
		done:   make(chan struct{}),
		readCh: make(chan []byte, readBuf),
	}
	s.active.Store(true)
	go s.readLoop()
	return s
}

func (this *TCPSocket) Read() ([]byte, error) {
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

func (this *TCPSocket) Write(data []byte) error {
	if this == nil || !this.active.Load() {
		return ErrClosed
	}
	var payload []byte
	if this.frame == FrameLengthPrefix {
		payload = make([]byte, 4+len(data))
		binary.BigEndian.PutUint32(payload[:4], uint32(len(data)))
		copy(payload[4:], data)
	} else {
		payload = data
	}
	this.writeMu.Lock()
	defer this.writeMu.Unlock()
	if !this.active.Load() {
		return ErrClosed
	}
	_, err := this.conn.Write(payload)
	if err != nil {
		_ = this.Close()
		return err
	}
	return nil
}

func (this *TCPSocket) Close() error {
	if this == nil || !this.active.CompareAndSwap(true, false) {
		return ErrClosed
	}
	close(this.done)
	return this.conn.Close()
}

func (this *TCPSocket) LocalAddr() net.Addr {
	if this == nil || this.conn == nil {
		return nil
	}
	return this.conn.LocalAddr()
}

func (this *TCPSocket) RemoteAddr() net.Addr {
	if this == nil || this.conn == nil {
		return nil
	}
	return this.conn.RemoteAddr()
}

func (this *TCPSocket) readLoop() {
	defer close(this.readCh)
	if this.frame == FrameRaw {
		buf := make([]byte, 32*1024)
		for this.active.Load() {
			n, err := this.conn.Read(buf)
			if err != nil {
				return
			}
			msg := append([]byte(nil), buf[:n]...)
			select {
			case <-this.done:
				return
			case this.readCh <- msg:
			}
		}
		return
	}
	var pending []byte
	tmp := make([]byte, 32*1024)
	for this.active.Load() {
		n, err := this.conn.Read(tmp)
		if err != nil {
			return
		}
		pending = append(pending, tmp[:n]...)
		for {
			if len(pending) < 4 {
				break
			}
			size := binary.BigEndian.Uint32(pending[:4])
			if size > 16*1024*1024 {
				return
			}
			if len(pending) < 4+int(size) {
				break
			}
			msg := append([]byte(nil), pending[4:4+size]...)
			pending = pending[4+size:]
			select {
			case <-this.done:
				return
			case this.readCh <- msg:
			}
		}
	}
}

func readFrame(conn net.Conn, frame FrameMode) ([]byte, error) {
	if frame == FrameRaw {
		buf := make([]byte, 32*1024)
		n, err := conn.Read(buf)
		if err != nil {
			return nil, err
		}
		return buf[:n], nil
	}
	var hdr [4]byte
	if _, err := io.ReadFull(conn, hdr[:]); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint32(hdr[:])
	if size > 16*1024*1024 {
		return nil, ErrInvalidArgument
	}
	buf := make([]byte, size)
	if _, err := io.ReadFull(conn, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// DialTCP 连接 TCP。Token 非空时作为第一条成帧消息发送。
func DialTCP(ctx context.Context, address string, opts DialOptions) (*Connector, error) {
	opts = normalizeDial(opts)
	if ctx == nil {
		ctx = context.Background()
	}
	dctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	var d net.Dialer
	conn, err := d.DialContext(dctx, "tcp", address)
	if err != nil {
		return nil, utils.Wrap(err, "dial tcp")
	}
	if opts.TLS != nil {
		tc := tls.Client(conn, opts.TLS)
		if err := tc.HandshakeContext(dctx); err != nil {
			closeQuiet(conn)
			return nil, utils.Wrap(err, "tls handshake")
		}
		conn = tc
	}
	sock := newTCPSocket(conn, opts.Frame, opts.ReadBuffer, opts.WriteBuffer)
	c := &Connector{}
	if err := c.Constructor(sock, opts.Logger, opts.HeartbeatInterval, opts.HeartbeatTimeout, opts.ReadBuffer); err != nil {
		return nil, err
	}
	if opts.Token != "" {
		if err := c.Send([]byte(opts.Token)); err != nil {
			_ = c.Close()
			return nil, utils.Wrap(err, "send token")
		}
	}
	return c, nil
}

// TCPListener TCP 监听。
type TCPListener struct {
	ln     net.Listener
	opts   ListenOptions
	accept chan *Connector
	done   chan struct{}
	closed atomic.Bool
	addr   net.Addr
}

// ListenTCP 监听 TCP（可用 :0）。
func ListenTCP(address string, opts ListenOptions) (*TCPListener, error) {
	opts = normalizeListen(opts)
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
		return nil, utils.Wrap(err, "listen tcp")
	}
	l := &TCPListener{
		ln:     ln,
		opts:   opts,
		accept: make(chan *Connector, 64),
		done:   make(chan struct{}),
		addr:   ln.Addr(),
	}
	go l.serve()
	return l, nil
}

func (this *TCPListener) serve() {
	for {
		conn, err := this.ln.Accept()
		if err != nil {
			return
		}
		go this.handle(conn)
	}
}

func (this *TCPListener) handle(conn net.Conn) {
	if this.opts.VerifyTCP != nil {
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		token, err := readFrame(conn, this.opts.Frame)
		_ = conn.SetReadDeadline(time.Time{})
		if err != nil {
			closeQuiet(conn)
			return
		}
		if err := this.opts.VerifyTCP(conn, token); err != nil {
			closeQuiet(conn)
			return
		}
	}
	sock := newTCPSocket(conn, this.opts.Frame, this.opts.ReadBuffer, this.opts.WriteBuffer)
	c := &Connector{}
	if err := c.Constructor(sock, this.opts.Logger, this.opts.HeartbeatInterval, this.opts.HeartbeatTimeout, this.opts.ReadBuffer); err != nil {
		closeQuiet(conn)
		return
	}
	select {
	case <-this.done:
		_ = c.Close()
	case this.accept <- c:
	}
}

func (this *TCPListener) Accept(ctx context.Context) (*Connector, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return waitAccept(ctx, this.accept, this.done)
}

func (this *TCPListener) Close() error {
	if !this.closed.CompareAndSwap(false, true) {
		return ErrClosed
	}
	close(this.done)
	return this.ln.Close()
}

func (this *TCPListener) Addr() net.Addr { return this.addr }

var (
	_ Socket   = (*TCPSocket)(nil)
	_ Listener = (*TCPListener)(nil)
)
