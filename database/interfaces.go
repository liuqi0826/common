package database

import (
	"context"
	"database/sql"
	"time"
)

// SQLDB SQL 访问抽象，便于替换实现与单测。
type SQLDB interface {
	Driver() string
	Connected() bool
	Ping() error
	PingContext(ctx context.Context) error
	Exec(query string, args ...any) (sql.Result, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) (*sql.Row, error)
	QueryRowContext(ctx context.Context, query string, args ...any) (*sql.Row, error)
	Prepare(query string) (*sql.Stmt, error)
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
	Begin() (*sql.Tx, error)
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	InTx(ctx context.Context, opts *sql.TxOptions, fn func(tx *sql.Tx) error) error
	Close() error
}

// KVStore 键值存储抽象。
type KVStore interface {
	Backend() string
	Connected() bool
	Set(key, value string, ttl time.Duration) error
	Get(key string) (string, error)
	Del(key string) error
	Close() error
}

var (
	_ SQLDB   = (*SQLProxy)(nil)
	_ KVStore = (*CacheProxy)(nil)
	_ KVStore = (*MemoryKV)(nil)
)
