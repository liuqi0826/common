package network

import (
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/liuqi0826/common/events"
)

// Connector 会话门面：消息收发、心跳与 events 分发。
type Connector struct {
	events.EventDispatcher

	mu     sync.Mutex
	socket Socket
	log    *slog.Logger

	active atomic.Bool
	buffer chan []byte
	done   chan struct{}

	hbInterval time.Duration
	hbTimeout  time.Duration
	lastRecv   atomic.Int64
}

// Constructor 包装底层 Socket 并启动读循环/心跳。
func (this *Connector) Constructor(socket Socket, logger *slog.Logger, hbInterval, hbTimeout time.Duration, readBuf int) error {
	if this == nil {
		return ErrInvalidArgument
	}
	if socket == nil {
		return ErrInvalidArgument
	}
	if readBuf <= 0 {
		readBuf = 64
	}
	this.socket = socket
	this.log = loggerOf(logger)
	this.buffer = make(chan []byte, readBuf)
	this.done = make(chan struct{})
	this.hbInterval = hbInterval
	this.hbTimeout = hbTimeout
	this.EventDispatcher.Constructor(this)
	this.active.Store(true)
	this.touch()
	go this.readLoop()
	if hbInterval > 0 {
		go this.heartbeatLoop()
	}
	if hbTimeout > 0 {
		go this.idleWatch()
	}
	return nil
}

func (this *Connector) touch() {
	this.lastRecv.Store(time.Now().UnixNano())
}

// Send 发送一条消息。
func (this *Connector) Send(data []byte) error {
	if this == nil || !this.active.Load() {
		return ErrClosed
	}
	this.mu.Lock()
	sock := this.socket
	this.mu.Unlock()
	if sock == nil {
		return ErrNotConnected
	}
	return sock.Write(data)
}

// Read 阻塞读取下一条用户消息（心跳包不会投递）。
func (this *Connector) Read() ([]byte, error) {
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

// Close 关闭会话（幂等）。
func (this *Connector) Close() error {
	if this == nil {
		return ErrClosed
	}
	if !this.active.CompareAndSwap(true, false) {
		return ErrClosed
	}
	close(this.done)

	this.mu.Lock()
	sock := this.socket
	this.socket = nil
	ch := this.buffer
	this.buffer = nil
	this.mu.Unlock()

	var err error
	if sock != nil {
		err = sock.Close()
	}
	if ch != nil {
		close(ch)
	}
	this.DispatchEvent(&events.Event{Type: events.CLOSE})
	return err
}

func (this *Connector) readLoop() {
	for {
		if !this.active.Load() {
			return
		}
		this.mu.Lock()
		sock := this.socket
		this.mu.Unlock()
		if sock == nil {
			return
		}
		data, err := sock.Read()
		if err != nil {
			if this.active.Load() {
				this.DispatchEvent(&events.Event{Type: events.IO_ERROR, Data: err.Error()})
				_ = this.Close()
			}
			return
		}
		this.touch()
		if this.shouldFilterHeartbeat(sock, data) {
			continue
		}
		this.mu.Lock()
		ch := this.buffer
		this.mu.Unlock()
		if ch == nil {
			return
		}
		select {
		case <-this.done:
			return
		case ch <- data:
		}
	}
}

func (this *Connector) heartbeatLoop() {
	t := time.NewTicker(this.hbInterval)
	defer t.Stop()
	for {
		select {
		case <-this.done:
			return
		case <-t.C:
			ping := []byte{heartbeatPing[0], heartbeatPing[1]}
			if err := this.Send(ping); err != nil {
				return
			}
		}
	}
}

func (this *Connector) idleWatch() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-this.done:
			return
		case <-t.C:
			last := time.Unix(0, this.lastRecv.Load())
			if time.Since(last) > this.hbTimeout {
				this.log.Warn("network heartbeat timeout")
				this.DispatchEvent(&events.Event{Type: events.IO_ERROR, Data: ErrTimeout.Error()})
				_ = this.Close()
				return
			}
		}
	}
}

// rawFramer 由使用原始字节流的 Socket 实现。
// FrameRaw 的一次 Read 没有消息边界，恰好读到两个 0 字节时不能当成心跳丢掉。
type rawFramer interface {
	RawFrame() bool
}

// shouldFilterHeartbeat 仅在启用心跳发送、且连接按消息成帧时，过滤两字节 {0,0}。
// 心跳关闭时，{0,0} 可能是业务数据，必须投递给 Read。
func (this *Connector) shouldFilterHeartbeat(sock Socket, data []byte) bool {
	if this.hbInterval <= 0 || !isHeartbeat(data) {
		return false
	}
	if raw, ok := sock.(rawFramer); ok && raw.RawFrame() {
		return false
	}
	return true
}

// Socket 返回底层 Socket。
func (this *Connector) Socket() Socket {
	if this == nil {
		return nil
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.socket
}

// Connected 是否仍可用。
func (this *Connector) Connected() bool {
	return this != nil && this.active.Load()
}
