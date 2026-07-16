package database

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/liuqi0826/common/utils"
	"github.com/redis/go-redis/v9"
	"github.com/syndtr/goleveldb/leveldb"
)

// CacheOptions 缓存连接选项。
type CacheOptions struct {
	RedisPoolSize int
	Logger        *slog.Logger
}

// DefaultCacheOptions 默认缓存选项。
func DefaultCacheOptions() CacheOptions {
	return CacheOptions{RedisPoolSize: 32}
}

// CacheProxy 统一 KV 封装（Redis / LevelDB）。
type CacheProxy struct {
	mu      sync.RWMutex
	redis   *redis.Client
	leveldb *leveldb.DB
	dbType  string
	state   atomic.Int32
	log     *slog.Logger
}

func (this *CacheProxy) setLogger(log *slog.Logger) {
	if log == nil {
		log = utils.DefaultLogger()
	}
	this.log = log
}

// OpenRedis 连接 Redis（默认选项）。
func OpenRedis(address, password string, db int) (*CacheProxy, error) {
	return OpenRedisOpts(address, password, db, DefaultCacheOptions())
}

// OpenRedisOpts 按选项连接 Redis。
func OpenRedisOpts(address, password string, db int, opts CacheOptions) (*CacheProxy, error) {
	if address == "" {
		return nil, ErrInvalidArgument
	}
	if opts.RedisPoolSize <= 0 {
		opts.RedisPoolSize = DefaultCacheOptions().RedisPoolSize
	}
	p := &CacheProxy{dbType: DriverRedis}
	p.setLogger(opts.Logger)
	p.redis = redis.NewClient(&redis.Options{
		Addr:     address,
		Password: password,
		DB:       db,
		PoolSize: opts.RedisPoolSize,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.redis.Ping(ctx).Err(); err != nil {
		_ = p.redis.Close()
		return nil, utils.Wrap(err, "redis ping")
	}
	p.state.Store(stateConnected)
	p.log.Info("redis connected", "addr", address, "db", db)
	return p, nil
}

// OpenLevelDB 打开 LevelDB。
func OpenLevelDB(path string) (*CacheProxy, error) {
	if path == "" {
		return nil, ErrInvalidArgument
	}
	p := &CacheProxy{dbType: DriverLevelDB}
	p.setLogger(nil)
	db, err := leveldb.OpenFile(path, nil)
	if err != nil {
		return nil, utils.Wrap(err, "leveldb open")
	}
	p.leveldb = db
	p.state.Store(stateConnected)
	p.log.Info("leveldb opened", "path", path)
	return p, nil
}

func (this *CacheProxy) require() error {
	if this == nil || this.state.Load() != stateConnected {
		return ErrNotConnected
	}
	return nil
}

func (this *CacheProxy) Backend() string {
	if this == nil {
		return ""
	}
	return this.dbType
}

func (this *CacheProxy) Connected() bool {
	return this != nil && this.state.Load() == stateConnected
}

// Set 写入；ttl=0 表示不过期（LevelDB 忽略 ttl）。
func (this *CacheProxy) Set(key, value string, ttl time.Duration) error {
	if err := this.require(); err != nil {
		return err
	}
	if key == "" {
		return ErrInvalidArgument
	}
	this.mu.RLock()
	defer this.mu.RUnlock()
	switch this.dbType {
	case DriverRedis:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return this.redis.Set(ctx, key, value, ttl).Err()
	case DriverLevelDB:
		return this.leveldb.Put([]byte(key), []byte(value), nil)
	default:
		return ErrUnsupported
	}
}

func (this *CacheProxy) Get(key string) (string, error) {
	if err := this.require(); err != nil {
		return "", err
	}
	this.mu.RLock()
	defer this.mu.RUnlock()
	switch this.dbType {
	case DriverRedis:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		val, err := this.redis.Get(ctx, key).Result()
		if err == redis.Nil {
			return "", ErrNotFound
		}
		return val, err
	case DriverLevelDB:
		res, err := this.leveldb.Get([]byte(key), nil)
		if err != nil {
			if errors.Is(err, leveldb.ErrNotFound) {
				return "", ErrNotFound
			}
			return "", err
		}
		return string(res), nil
	default:
		return "", ErrUnsupported
	}
}

func (this *CacheProxy) Del(key string) error {
	if err := this.require(); err != nil {
		return err
	}
	this.mu.RLock()
	defer this.mu.RUnlock()
	switch this.dbType {
	case DriverRedis:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return this.redis.Del(ctx, key).Err()
	case DriverLevelDB:
		err := this.leveldb.Delete([]byte(key), nil)
		if err != nil && errors.Is(err, leveldb.ErrNotFound) {
			return nil
		}
		return err
	default:
		return ErrUnsupported
	}
}

func (this *CacheProxy) Close() error {
	if this == nil {
		return ErrNotConnected
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.closeLocked()
}

func (this *CacheProxy) closeLocked() error {
	if this.state.Load() != stateConnected {
		return ErrNotConnected
	}
	var err error
	switch this.dbType {
	case DriverRedis:
		if this.redis != nil {
			err = this.redis.Close()
			this.redis = nil
		}
	case DriverLevelDB:
		if this.leveldb != nil {
			err = this.leveldb.Close()
			this.leveldb = nil
		}
	}
	this.state.Store(stateDisconnected)
	return err
}

func (this *CacheProxy) Redis() *redis.Client {
	if this == nil || this.dbType != DriverRedis {
		return nil
	}
	return this.redis
}

func (this *CacheProxy) LevelDB() *leveldb.DB {
	if this == nil || this.dbType != DriverLevelDB {
		return nil
	}
	return this.leveldb
}
