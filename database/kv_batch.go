package database

import (
	"context"
	"errors"
	"time"

	"github.com/liuqi0826/common/utils"
	"github.com/redis/go-redis/v9"
	"github.com/syndtr/goleveldb/leveldb"
)

// KVBatch 批量键值操作（可选能力）。
type KVBatch interface {
	KVStore
	MGet(keys []string) (map[string]string, error)
	MSet(kvs map[string]string, ttl time.Duration) error
	MDel(keys []string) error
}

var (
	_ KVBatch = (*CacheProxy)(nil)
	_ KVBatch = (*MemoryKV)(nil)
)

// MGet 批量获取；缺失键不出现在结果中。
func (this *CacheProxy) MGet(keys []string) (map[string]string, error) {
	if err := this.require(); err != nil {
		return nil, err
	}
	out := make(map[string]string, len(keys))
	if len(keys) == 0 {
		return out, nil
	}
	this.mu.RLock()
	defer this.mu.RUnlock()
	switch this.dbType {
	case DriverRedis:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		vals, err := this.redis.MGet(ctx, keys...).Result()
		if err != nil {
			return nil, err
		}
		for i, v := range vals {
			if v == nil {
				continue
			}
			if s, ok := v.(string); ok {
				out[keys[i]] = s
			}
		}
		return out, nil
	case DriverLevelDB:
		for _, k := range keys {
			res, err := this.leveldb.Get([]byte(k), nil)
			if err != nil {
				if errors.Is(err, leveldb.ErrNotFound) {
					continue
				}
				return nil, err
			}
			out[k] = string(res)
		}
		return out, nil
	default:
		return nil, ErrUnsupported
	}
}

// MSet 批量写入；同一 ttl 应用于全部键（LevelDB 忽略 ttl）。
func (this *CacheProxy) MSet(kvs map[string]string, ttl time.Duration) error {
	if err := this.require(); err != nil {
		return err
	}
	if len(kvs) == 0 {
		return nil
	}
	this.mu.RLock()
	defer this.mu.RUnlock()
	switch this.dbType {
	case DriverRedis:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		pipe := this.redis.Pipeline()
		for k, v := range kvs {
			pipe.Set(ctx, k, v, ttl)
		}
		_, err := pipe.Exec(ctx)
		return err
	case DriverLevelDB:
		batch := new(leveldb.Batch)
		for k, v := range kvs {
			batch.Put([]byte(k), []byte(v))
		}
		return this.leveldb.Write(batch, nil)
	default:
		return ErrUnsupported
	}
}

// MDel 批量删除。
func (this *CacheProxy) MDel(keys []string) error {
	if err := this.require(); err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}
	this.mu.RLock()
	defer this.mu.RUnlock()
	switch this.dbType {
	case DriverRedis:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return this.redis.Del(ctx, keys...).Err()
	case DriverLevelDB:
		batch := new(leveldb.Batch)
		for _, k := range keys {
			batch.Delete([]byte(k))
		}
		return this.leveldb.Write(batch, nil)
	default:
		return ErrUnsupported
	}
}

// WithRedisPipeline 在 Redis Pipeline 中执行自定义命令。
func (this *CacheProxy) WithRedisPipeline(ctx context.Context, fn func(pipe redis.Pipeliner) error) error {
	if err := this.require(); err != nil {
		return err
	}
	if this.dbType != DriverRedis {
		return utils.Wrap(ErrUnsupported, "redis pipeline")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	this.mu.RLock()
	defer this.mu.RUnlock()
	pipe := this.redis.Pipeline()
	if err := fn(pipe); err != nil {
		return err
	}
	_, err := pipe.Exec(ctx)
	return err
}

// MGet 批量获取（MemoryKV）。
func (this *MemoryKV) MGet(keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		v, err := this.Get(k)
		if err == ErrNotFound {
			continue
		}
		if err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, nil
}

// MSet 批量写入（MemoryKV）。
func (this *MemoryKV) MSet(kvs map[string]string, ttl time.Duration) error {
	for k, v := range kvs {
		if err := this.Set(k, v, ttl); err != nil {
			return err
		}
	}
	return nil
}

// MDel 批量删除（MemoryKV）。
func (this *MemoryKV) MDel(keys []string) error {
	for _, k := range keys {
		if err := this.Del(k); err != nil {
			return err
		}
	}
	return nil
}
