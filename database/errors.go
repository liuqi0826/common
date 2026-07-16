package database

import "errors"

var (
	// ErrNotConnected 表示尚未连接或已关闭。
	ErrNotConnected = errors.New("database: not connected")
	// ErrNotFound 表示键不存在。
	ErrNotFound = errors.New("database: not found")
	// ErrUnsupported 表示当前后端不支持该操作。
	ErrUnsupported = errors.New("database: unsupported")
	// ErrInvalidArgument 表示参数非法。
	ErrInvalidArgument = errors.New("database: invalid argument")
)
