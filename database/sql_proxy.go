package database

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/liuqi0826/common/utils"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

// SQLOptions 配置 SQL 连接池与健康检查。
type SQLOptions struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	// PingInterval >0 时启用后台 Ping；<=0 关闭。
	PingInterval time.Duration
	// AutoReconnect 在 Ping 失败或断线后尝试重建连接（需保留 dsn）。
	AutoReconnect bool
	// ReconnectWait 重连失败后的等待间隔；<=0 且开启 AutoReconnect 时默认 2s。
	ReconnectWait time.Duration
	Logger        *slog.Logger
}

// DefaultSQLOptions 返回偏保守的默认池参数。
func DefaultSQLOptions() SQLOptions {
	return SQLOptions{
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
		PingInterval:    10 * time.Second,
		ReconnectWait:   2 * time.Second,
	}
}

func normalizeSQLOptions(opts SQLOptions) SQLOptions {
	def := DefaultSQLOptions()
	if opts.MaxOpenConns <= 0 {
		opts.MaxOpenConns = def.MaxOpenConns
	}
	if opts.MaxIdleConns <= 0 {
		opts.MaxIdleConns = def.MaxIdleConns
	}
	if opts.ConnMaxLifetime <= 0 {
		opts.ConnMaxLifetime = def.ConnMaxLifetime
	}
	if opts.ConnMaxIdleTime <= 0 {
		opts.ConnMaxIdleTime = def.ConnMaxIdleTime
	}
	if opts.AutoReconnect && opts.ReconnectWait <= 0 {
		opts.ReconnectWait = def.ReconnectWait
	}
	if opts.Logger == nil {
		opts.Logger = utils.DefaultLogger()
	}
	return opts
}

// SQLProxy 封装 database/sql。
type SQLProxy struct {
	mu     sync.Mutex
	db     *sql.DB
	driver string
	dsn    string
	opts   SQLOptions
	state  atomic.Int32
	cancel context.CancelFunc
	log    *slog.Logger
}

// OpenSQL 打开指定驱动的数据库。
func OpenSQL(driver, dsn string, opts SQLOptions) (*SQLProxy, error) {
	if driver == "" || dsn == "" {
		return nil, ErrInvalidArgument
	}
	opts = normalizeSQLOptions(opts)

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, utils.Wrap(err, "database open")
	}
	db.SetMaxOpenConns(opts.MaxOpenConns)
	db.SetMaxIdleConns(opts.MaxIdleConns)
	db.SetConnMaxLifetime(opts.ConnMaxLifetime)
	db.SetConnMaxIdleTime(opts.ConnMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, utils.Wrap(err, "database ping")
	}

	p := &SQLProxy{
		db:     db,
		driver: driver,
		dsn:    dsn,
		opts:   opts,
		log:    opts.Logger,
	}
	p.state.Store(stateConnected)
	if opts.PingInterval > 0 {
		runCtx, runCancel := context.WithCancel(context.Background())
		p.cancel = runCancel
		go p.healthLoop(runCtx, opts.PingInterval)
	}
	opts.Logger.Info("database connected", "driver", driver)
	return p, nil
}

// OpenMySQL 使用默认选项连接 MySQL。
func OpenMySQL(dsn string) (*SQLProxy, error) {
	return OpenSQL(DriverMySQL, dsn, DefaultSQLOptions())
}

// OpenSQLite 使用默认选项连接 SQLite（纯 Go / modernc）。
func OpenSQLite(path string) (*SQLProxy, error) {
	return OpenSQL(DriverSQLite, path, DefaultSQLOptions())
}

// OpenPostgres 使用默认选项连接 PostgreSQL（pgx）。
func OpenPostgres(dsn string) (*SQLProxy, error) {
	return OpenSQL(DriverPostgres, dsn, DefaultSQLOptions())
}

func (this *SQLProxy) healthLoop(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if this.state.Load() == stateConnected {
				db, err := this.requireDB()
				if err != nil {
					continue
				}
				pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				err = db.PingContext(pingCtx)
				cancel()
				if err != nil {
					this.state.Store(stateDisconnected)
					this.log.Warn("database ping failed", "err", err)
					if this.opts.AutoReconnect {
						if rerr := this.Reconnect(); rerr != nil {
							this.log.Warn("database reconnect failed", "err", rerr)
						}
					}
				}
				continue
			}
			if this.opts.AutoReconnect {
				if err := this.Reconnect(); err != nil {
					this.log.Warn("database reconnect failed", "err", err)
					if this.opts.ReconnectWait > 0 {
						select {
						case <-ctx.Done():
							return
						case <-time.After(this.opts.ReconnectWait):
						}
					}
				}
			}
		}
	}
}

// Reconnect 使用保存的 driver/dsn 重建连接（不停止健康检查协程）。
func (this *SQLProxy) Reconnect() error {
	if this == nil {
		return ErrNotConnected
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.dsn == "" || this.driver == "" {
		return ErrNotConnected
	}
	if this.db != nil {
		_ = this.db.Close()
		this.db = nil
	}
	db, err := sql.Open(this.driver, this.dsn)
	if err != nil {
		this.state.Store(stateDisconnected)
		return utils.Wrap(err, "database reopen")
	}
	db.SetMaxOpenConns(this.opts.MaxOpenConns)
	db.SetMaxIdleConns(this.opts.MaxIdleConns)
	db.SetConnMaxLifetime(this.opts.ConnMaxLifetime)
	db.SetConnMaxIdleTime(this.opts.ConnMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		this.state.Store(stateDisconnected)
		return utils.Wrap(err, "database reconnect ping")
	}
	this.db = db
	this.state.Store(stateConnected)
	this.log.Info("database reconnected", "driver", this.driver)
	return nil
}

func (this *SQLProxy) requireDB() (*sql.DB, error) {
	if this == nil || this.state.Load() != stateConnected {
		return nil, ErrNotConnected
	}
	this.mu.Lock()
	db := this.db
	this.mu.Unlock()
	if db == nil {
		return nil, ErrNotConnected
	}
	return db, nil
}

// Driver 返回驱动名。
func (this *SQLProxy) Driver() string {
	if this == nil {
		return ""
	}
	return this.driver
}

// DB 返回底层 *sql.DB；未连接时为 nil。
func (this *SQLProxy) DB() *sql.DB {
	if this == nil {
		return nil
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.db
}

// Connected 是否处于已连接状态。
func (this *SQLProxy) Connected() bool {
	return this != nil && this.state.Load() == stateConnected
}

func (this *SQLProxy) Prepare(query string) (*sql.Stmt, error) {
	db, err := this.requireDB()
	if err != nil {
		return nil, err
	}
	return db.Prepare(query)
}

func (this *SQLProxy) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	db, err := this.requireDB()
	if err != nil {
		return nil, err
	}
	return db.PrepareContext(ctx, query)
}

func (this *SQLProxy) Query(query string, args ...any) (*sql.Rows, error) {
	db, err := this.requireDB()
	if err != nil {
		return nil, err
	}
	return db.Query(query, args...)
}

func (this *SQLProxy) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	db, err := this.requireDB()
	if err != nil {
		return nil, err
	}
	return db.QueryContext(ctx, query, args...)
}

func (this *SQLProxy) QueryRow(query string, args ...any) (*sql.Row, error) {
	db, err := this.requireDB()
	if err != nil {
		return nil, err
	}
	return db.QueryRow(query, args...), nil
}

func (this *SQLProxy) QueryRowContext(ctx context.Context, query string, args ...any) (*sql.Row, error) {
	db, err := this.requireDB()
	if err != nil {
		return nil, err
	}
	return db.QueryRowContext(ctx, query, args...), nil
}

func (this *SQLProxy) Exec(query string, args ...any) (sql.Result, error) {
	db, err := this.requireDB()
	if err != nil {
		return nil, err
	}
	return db.Exec(query, args...)
}

func (this *SQLProxy) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	db, err := this.requireDB()
	if err != nil {
		return nil, err
	}
	return db.ExecContext(ctx, query, args...)
}

func (this *SQLProxy) Begin() (*sql.Tx, error) {
	db, err := this.requireDB()
	if err != nil {
		return nil, err
	}
	return db.Begin()
}

func (this *SQLProxy) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	db, err := this.requireDB()
	if err != nil {
		return nil, err
	}
	return db.BeginTx(ctx, opts)
}

// InTx 在事务中执行 fn，成功提交，失败回滚。
func (this *SQLProxy) InTx(ctx context.Context, opts *sql.TxOptions, fn func(tx *sql.Tx) error) (err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	tx, err := this.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = fn(tx); err != nil {
		return err
	}
	err = tx.Commit()
	return err
}

func (this *SQLProxy) Ping() error {
	return this.PingContext(context.Background())
}

func (this *SQLProxy) PingContext(ctx context.Context) error {
	db, err := this.requireDB()
	if err != nil {
		return err
	}
	if err := db.PingContext(ctx); err != nil {
		this.state.Store(stateDisconnected)
		return err
	}
	return nil
}

func (this *SQLProxy) Close() error {
	if this == nil {
		return ErrNotConnected
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.cancel != nil {
		this.cancel()
		this.cancel = nil
	}
	if this.db == nil {
		this.dsn = ""
		this.state.Store(stateDisconnected)
		return ErrNotConnected
	}
	err := this.db.Close()
	this.db = nil
	this.dsn = "" // 禁止 Close 后再自动重连
	this.state.Store(stateDisconnected)
	return err
}
