package events

import (
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const stressListenerN = 10_000

var stressEventTypes = []string{
	MESSAGE, CLICK, CHANGE, UPDATE, RENDER, RESIZE, KEY_DOWN,
	POINTER_DOWN, TOUCH_START, PROGRESS, ERROR, CONNECT, DISCONNECT,
	WINDOW_FOCUS, SCROLL, INPUT, SUBMIT, COMPLETE, START, STOP,
}

func stressHandler(hits *atomic.Uint64) func(*Event) {
	return func(*Event) {
		hits.Add(1)
	}
}

func countSubs(d *EventDispatcher) (typeCount, listenerCount int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, list := range d.subs {
		typeCount++
		listenerCount += len(list)
	}
	return
}

// TestStress10kRegisterDispatchUnregister 注册一万监听器，随机抛出，再全部注销。
func TestStress10kRegisterDispatchUnregister(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping stress in -short")
	}

	d := &EventDispatcher{}
	d.Constructor(nil)

	var hits atomic.Uint64
	handler := stressHandler(&hits)
	targets := make([]*int, stressListenerN)
	types := make([]string, stressListenerN)

	regStart := time.Now()
	for i := 0; i < stressListenerN; i++ {
		id := new(int)
		*id = i
		targets[i] = id
		types[i] = stressEventTypes[i%len(stressEventTypes)]
		d.AddEventListener(types[i], handler, id)
	}
	regDur := time.Since(regStart)

	_, n := countSubs(d)
	if n != stressListenerN {
		t.Fatalf("after register: listeners=%d want %d", n, stressListenerN)
	}
	if regDur > 2*time.Second {
		t.Fatalf("register %d listeners blocked: took %s", stressListenerN, regDur)
	}
	t.Logf("register %d listeners: %s (%.0f ns/op)", stressListenerN, regDur, float64(regDur.Nanoseconds())/float64(stressListenerN))

	rng := rand.New(rand.NewSource(42))
	dispatchRounds := 1_000
	dispStart := time.Now()
	for i := 0; i < dispatchRounds; i++ {
		typ := stressEventTypes[rng.Intn(len(stressEventTypes))]
		d.DispatchEvent(&Event{Type: typ, Data: i})
	}
	dispDur := time.Since(dispStart)
	if hits.Load() == 0 {
		t.Fatal("expected some listener hits after random dispatch")
	}
	if dispDur > 5*time.Second {
		t.Fatalf("dispatch %d rounds blocked: took %s", dispatchRounds, dispDur)
	}
	t.Logf("dispatch %d random events: %s hits=%d", dispatchRounds, dispDur, hits.Load())

	unregStart := time.Now()
	for i := 0; i < stressListenerN; i++ {
		d.RemoveEventListener(types[i], handler, targets[i])
	}
	unregDur := time.Since(unregStart)
	tc, n := countSubs(d)
	if n != 0 || tc != 0 {
		t.Fatalf("after unregister: types=%d listeners=%d want 0", tc, n)
	}
	if unregDur > 3*time.Second {
		t.Fatalf("unregister %d listeners blocked: took %s", stressListenerN, unregDur)
	}
	t.Logf("unregister %d listeners: %s", stressListenerN, unregDur)
}

// TestStressRandomMix 并发下对一万容量做随机注册/抛出/注销，检查无死锁与最终清空。
func TestStressRandomMix(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping stress in -short")
	}

	d := &EventDispatcher{}
	d.Constructor(nil)

	var hits atomic.Uint64
	handler := stressHandler(&hits)

	const slots = stressListenerN
	targets := make([]*int, slots)
	types := make([]string, slots)
	active := make([]atomic.Bool, slots)
	for i := 0; i < slots; i++ {
		id := new(int)
		*id = i
		targets[i] = id
		types[i] = stressEventTypes[i%len(stressEventTypes)]
	}

	const workers = 8
	const opsPerWorker = 20_000
	var wg sync.WaitGroup
	wg.Add(workers)
	start := time.Now()

	for w := 0; w < workers; w++ {
		w := w
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewSource(int64(1000 + w)))
			for op := 0; op < opsPerWorker; op++ {
				i := rng.Intn(slots)
				switch rng.Intn(3) {
				case 0:
					d.AddEventListener(types[i], handler, targets[i])
					active[i].Store(true)
				case 1:
					d.DispatchEvent(&Event{Type: types[i]})
				default:
					d.RemoveEventListener(types[i], handler, targets[i])
					active[i].Store(false)
				}
			}
		}()
	}
	wg.Wait()
	mixDur := time.Since(start)
	if mixDur > 15*time.Second {
		t.Fatalf("random mix blocked: took %s", mixDur)
	}
	t.Logf("random mix workers=%d ops=%d: %s hits=%d", workers, workers*opsPerWorker, mixDur, hits.Load())

	for i := 0; i < slots; i++ {
		d.RemoveEventListener(types[i], handler, targets[i])
	}
	tc, n := countSubs(d)
	if n != 0 || tc != 0 {
		t.Fatalf("cleanup incomplete: types=%d listeners=%d", tc, n)
	}
}

// TestStressMemoryLeak 多轮 1 万注册→随机抛出→注销，观察堆占用是否持续爬升。
func TestStressMemoryLeak(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping stress in -short")
	}

	readHeap := func() uint64 {
		runtime.GC()
		runtime.GC()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		return ms.HeapAlloc
	}

	baseline := readHeap()
	var peakGrowth uint64
	const cycles = 8

	for c := 0; c < cycles; c++ {
		d := &EventDispatcher{}
		d.Constructor(nil)
		var hits atomic.Uint64
		handler := stressHandler(&hits)
		targets := make([]*int, stressListenerN)
		types := make([]string, stressListenerN)

		for i := 0; i < stressListenerN; i++ {
			id := new(int)
			*id = i
			targets[i] = id
			types[i] = stressEventTypes[i%len(stressEventTypes)]
			d.AddEventListener(types[i], handler, id)
		}

		rng := rand.New(rand.NewSource(int64(c + 1)))
		for i := 0; i < 500; i++ {
			d.DispatchEvent(&Event{Type: stressEventTypes[rng.Intn(len(stressEventTypes))]})
		}

		for i := 0; i < stressListenerN; i++ {
			d.RemoveEventListener(types[i], handler, targets[i])
		}
		if _, n := countSubs(d); n != 0 {
			t.Fatalf("cycle %d: leftover listeners=%d", c, n)
		}

		// 释放本轮本地引用，便于 GC。
		targets = nil
		types = nil
		handler = nil

		now := readHeap()
		var growth uint64
		if now > baseline {
			growth = now - baseline
		}
		if growth > peakGrowth {
			peakGrowth = growth
		}
		t.Logf("cycle %d heapAlloc=%s growth=%s hits=%d",
			c, formatBytes(now), formatBytes(growth), hits.Load())
	}

	final := readHeap()
	var finalGrowth uint64
	if final > baseline {
		finalGrowth = final - baseline
	}
	// 允许分配器/页缓存留有余量；若持续泄漏，一万×多轮会远超该阈值。
	const leakBudget = 8 << 20 // 8 MiB
	if finalGrowth > leakBudget {
		t.Fatalf("possible memory leak: baseline=%s final=%s growth=%s peakGrowth=%s budget=%s",
			formatBytes(baseline), formatBytes(final), formatBytes(finalGrowth),
			formatBytes(peakGrowth), formatBytes(leakBudget))
	}
	t.Logf("memory ok: baseline=%s final=%s growth=%s peakGrowth=%s",
		formatBytes(baseline), formatBytes(final), formatBytes(finalGrowth), formatBytes(peakGrowth))
}

func formatBytes(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := uint64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

func BenchmarkAddRemove10k(b *testing.B) {
	handler := func(*Event) {}
	targets := make([]*int, stressListenerN)
	types := make([]string, stressListenerN)
	for i := 0; i < stressListenerN; i++ {
		id := new(int)
		*id = i
		targets[i] = id
		types[i] = stressEventTypes[i%len(stressEventTypes)]
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d := &EventDispatcher{}
		d.Constructor(nil)
		for j := 0; j < stressListenerN; j++ {
			d.AddEventListener(types[j], handler, targets[j])
		}
		for j := 0; j < stressListenerN; j++ {
			d.RemoveEventListener(types[j], handler, targets[j])
		}
	}
}

func BenchmarkDispatch10kListeners(b *testing.B) {
	d := &EventDispatcher{}
	d.Constructor(nil)
	handler := func(*Event) {}
	typ := MESSAGE
	for i := 0; i < stressListenerN; i++ {
		id := new(int)
		*id = i
		d.AddEventListener(typ, handler, id)
	}
	ev := &Event{Type: typ}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d.DispatchEvent(ev)
	}
}
