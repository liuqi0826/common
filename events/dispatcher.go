package events

import (
	"reflect"
	"sync"
)

type IEventDispatcher interface {
	DispatchEvent(event *Event)
	AddEventListener(eventType string, listener func(*Event), target any)
	RemoveEventListener(eventType string, listener func(*Event), target any)
	HasEventListener(eventType string) bool
}

type EventDispatcher struct {
	mu   sync.Mutex
	host any
	subs map[string][]listener
}

type listener struct {
	fn     func(*Event)
	target any
	fnPtr  uintptr
}

// CreateEventDispatcher 创建事件分发器；host 用作默认 Event.Target（可为 nil）。
func CreateEventDispatcher(host any) *EventDispatcher {
	return &EventDispatcher{
		host: host,
		subs: make(map[string][]listener),
	}
}

func (this *EventDispatcher) DispatchEvent(event *Event) {
	if this == nil || event == nil {
		return
	}

	// 一层锁：仅在保护订阅表时持有；回调前拷贝切片，避免持锁回调死锁/竞态。
	this.mu.Lock()
	event.host = this
	if event.Target == nil {
		if this.host != nil {
			event.Target = this.host
		} else {
			event.Target = this
		}
	}
	src := this.subs[event.Type]
	handlers := make([]func(*Event), len(src))
	for i, l := range src {
		handlers[i] = l.fn
	}
	this.mu.Unlock()

	// 同步分发：避免共享 Event 的并发写，并保证发送方在返回前处理完成。
	for _, fn := range handlers {
		fn(event)
	}
}

func (this *EventDispatcher) AddEventListener(eventType string, listenerFn func(*Event), target any) {
	if this == nil || listenerFn == nil {
		return
	}

	entry := listener{
		fn:     listenerFn,
		target: target,
		fnPtr:  reflect.ValueOf(listenerFn).Pointer(),
	}

	this.mu.Lock()
	defer this.mu.Unlock()
	if this.subs == nil {
		this.subs = make(map[string][]listener)
	}
	list := this.subs[eventType]
	for _, l := range list {
		if l.fnPtr == entry.fnPtr && sameTarget(l.target, entry.target) {
			return
		}
	}
	this.subs[eventType] = append(list, entry)
}

func (this *EventDispatcher) RemoveEventListener(eventType string, listenerFn func(*Event), target any) {
	if this == nil || listenerFn == nil {
		return
	}

	fnPtr := reflect.ValueOf(listenerFn).Pointer()

	this.mu.Lock()
	defer this.mu.Unlock()
	list := this.subs[eventType]
	if len(list) == 0 {
		return
	}
	out := list[:0]
	for _, l := range list {
		if l.fnPtr == fnPtr && sameTarget(l.target, target) {
			continue
		}
		out = append(out, l)
	}
	if len(out) == 0 {
		// 空 type 清理：删除 map 桶，避免 HasEventListener 误报。
		delete(this.subs, eventType)
		return
	}
	// 避免持有已删除 listener 的引用。
	for i := len(out); i < len(list); i++ {
		list[i] = listener{}
	}
	this.subs[eventType] = out
}

func (this *EventDispatcher) HasEventListener(eventType string) bool {
	if this == nil {
		return false
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	return len(this.subs[eventType]) > 0
}

func sameTarget(a, b any) bool {
	if a == nil || b == nil {
		return a == b
	}
	ta, tb := reflect.TypeOf(a), reflect.TypeOf(b)
	if ta != tb {
		return false
	}
	if ta.Comparable() {
		return a == b
	}
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	switch va.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return va.Pointer() == vb.Pointer()
	default:
		// 不可比较且无指针语义的类型：退化为不可去重匹配。
		return false
	}
}
