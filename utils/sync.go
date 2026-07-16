package utils

import (
	"sync"
	"sync/atomic"
)

// Map 是类型安全的并发 map（基于 sync.Map）。
type Map[K comparable, V any] struct {
	m sync.Map
}

func (this *Map[K, V]) Store(key K, value V) {
	this.m.Store(key, value)
}

func (this *Map[K, V]) Load(key K) (value V, ok bool) {
	v, ok := this.m.Load(key)
	if !ok {
		return value, false
	}
	return v.(V), true
}

func (this *Map[K, V]) LoadOrStore(key K, value V) (actual V, loaded bool) {
	v, loaded := this.m.LoadOrStore(key, value)
	return v.(V), loaded
}

func (this *Map[K, V]) Delete(key K) {
	this.m.Delete(key)
}

func (this *Map[K, V]) LoadAndDelete(key K) (value V, loaded bool) {
	v, loaded := this.m.LoadAndDelete(key)
	if !loaded {
		return value, false
	}
	return v.(V), true
}

func (this *Map[K, V]) Range(fn func(key K, value V) bool) {
	this.m.Range(func(k, v any) bool {
		return fn(k.(K), v.(V))
	})
}

// Pool 是类型安全的 sync.Pool。
type Pool[T any] struct {
	pool sync.Pool
	New  func() T
}

func (this *Pool[T]) Get() T {
	if v := this.pool.Get(); v != nil {
		return v.(T)
	}
	if this.New != nil {
		return this.New()
	}
	var zero T
	return zero
}

func (this *Pool[T]) Put(v T) {
	this.pool.Put(v)
}

// OnceValue 缓存 fn 的首次结果（成功或失败都只执行一次）。
type OnceValue[T any] struct {
	once sync.Once
	val  T
	err  error
	fn   func() (T, error)
}

// CreateOnceValue 创建懒加载值。
func CreateOnceValue[T any](fn func() (T, error)) *OnceValue[T] {
	return &OnceValue[T]{fn: fn}
}

func (this *OnceValue[T]) Get() (T, error) {
	this.once.Do(func() {
		if this.fn != nil {
			this.val, this.err = this.fn()
		}
	})
	return this.val, this.err
}

// ErrGroup 等待一组 goroutine，返回首个非 nil 错误（其余继续跑完）。
type ErrGroup struct {
	wg   sync.WaitGroup
	once sync.Once
	err  error
	sem  chan struct{} // 可选并发上限
}

// CreateErrGroup 创建 ErrGroup；limit<=0 表示不限制并发。
func CreateErrGroup(limit int) *ErrGroup {
	g := &ErrGroup{}
	if limit > 0 {
		g.sem = make(chan struct{}, limit)
	}
	return g
}

// Go 启动任务。
func (this *ErrGroup) Go(fn func() error) {
	this.wg.Add(1)
	go func() {
		defer this.wg.Done()
		if this.sem != nil {
			this.sem <- struct{}{}
			defer func() { <-this.sem }()
		}
		if err := fn(); err != nil {
			this.once.Do(func() { this.err = err })
		}
	}()
}

// Wait 等待全部结束并返回首个错误。
func (this *ErrGroup) Wait() error {
	this.wg.Wait()
	return this.err
}

// AtomicBool 便于兼容旧代码的原子布尔（Go 1.19+ 已有 atomic.Bool，此处提供别名写法）。
type AtomicBool = atomic.Bool

// AtomicInt64 同 atomic.Int64。
type AtomicInt64 = atomic.Int64
