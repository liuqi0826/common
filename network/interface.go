package network

import (
	"context"
	"net"
)

// Socket 底层会话字节通路（消息边界由实现决定）。
type Socket interface {
	Read() ([]byte, error)
	Write([]byte) error
	Close() error
	LocalAddr() net.Addr
	RemoteAddr() net.Addr
}

// Listener 接受入站会话。
type Listener interface {
	Accept(ctx context.Context) (*Connector, error)
	Close() error
	Addr() net.Addr
}
