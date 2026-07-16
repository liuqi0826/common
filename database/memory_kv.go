package database

import (
	"sync"
	"sync/atomic"
	"time"
)

type memoryEntry struct {
	value  string
	expiry time.Time // zero = forever
}

// MemoryKV 进程内 KV（支持 TTL），适合测试与本地缓存。
type MemoryKV struct {
	mu    sync.RWMutex
	data  map[string]memoryEntry
	state atomic.Int32
}

// CreateMemoryKV 创建内存 KV。
func CreateMemoryKV() *MemoryKV {
	m := &MemoryKV{data: make(map[string]memoryEntry)}
	m.state.Store(stateConnected)
	return m
}

func (this *MemoryKV) Backend() string { return "memory" }

func (this *MemoryKV) Connected() bool {
	return this != nil && this.state.Load() == stateConnected
}

func (this *MemoryKV) Set(key, value string, ttl time.Duration) error {
	if this == nil || this.state.Load() != stateConnected {
		return ErrNotConnected
	}
	if key == "" {
		return ErrInvalidArgument
	}
	e := memoryEntry{value: value}
	if ttl > 0 {
		e.expiry = time.Now().Add(ttl)
	}
	this.mu.Lock()
	this.data[key] = e
	this.mu.Unlock()
	return nil
}

func (this *MemoryKV) Get(key string) (string, error) {
	if this == nil || this.state.Load() != stateConnected {
		return "", ErrNotConnected
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	e, ok := this.data[key]
	if !ok {
		return "", ErrNotFound
	}
	if !e.expiry.IsZero() && time.Now().After(e.expiry) {
		delete(this.data, key)
		return "", ErrNotFound
	}
	return e.value, nil
}

func (this *MemoryKV) Del(key string) error {
	if this == nil || this.state.Load() != stateConnected {
		return ErrNotConnected
	}
	this.mu.Lock()
	delete(this.data, key)
	this.mu.Unlock()
	return nil
}

func (this *MemoryKV) Close() error {
	if this == nil {
		return ErrNotConnected
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	if this.state.Load() != stateConnected {
		return ErrNotConnected
	}
	this.data = nil
	this.state.Store(stateDisconnected)
	return nil
}

// Len 返回当前未过期条目数（会顺带清理过期项）。
func (this *MemoryKV) Len() int {
	if this == nil || this.state.Load() != stateConnected {
		return 0
	}
	now := time.Now()
	this.mu.Lock()
	defer this.mu.Unlock()
	n := 0
	for k, e := range this.data {
		if !e.expiry.IsZero() && now.After(e.expiry) {
			delete(this.data, k)
			continue
		}
		n++
	}
	return n
}
