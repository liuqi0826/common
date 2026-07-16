package network

import "errors"

var (
	// ErrClosed 表示连接或监听已关闭。
	ErrClosed = errors.New("network: closed")
	// ErrNotConnected 表示尚未建立连接。
	ErrNotConnected = errors.New("network: not connected")
	// ErrTimeout 表示操作超时。
	ErrTimeout = errors.New("network: timeout")
	// ErrInvalidArgument 表示参数无效。
	ErrInvalidArgument = errors.New("network: invalid argument")
	// ErrBusy 表示写缓冲已满。
	ErrBusy = errors.New("network: busy")
	// ErrHandshake 表示握手或校验失败。
	ErrHandshake = errors.New("network: handshake failed")
	// ErrNotFound 表示 listener 等资源不存在。
	ErrNotFound = errors.New("network: not found")
)
