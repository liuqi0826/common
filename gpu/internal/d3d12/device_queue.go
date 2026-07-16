//go:build windows

package d3d12

import (
	"fmt"
	"syscall"
	"unsafe"
)

// queueAllocatorFence 持有 W0.4 提交原语。
type queueAllocatorFence struct {
	queue      unsafe.Pointer
	allocator  unsafe.Pointer
	fence      unsafe.Pointer
	fenceEvent uintptr
}

func (this *queueAllocatorFence) releaseAll() {
	if this == nil {
		return
	}
	if this.fenceEvent != 0 {
		syscall.CloseHandle(syscall.Handle(this.fenceEvent))
		this.fenceEvent = 0
	}
	release(this.fence)
	this.fence = nil
	release(this.allocator)
	this.allocator = nil
	release(this.queue)
	this.queue = nil
}

// createQueueAllocatorFence 创建 Queue → Allocator → Fence（及等待事件），
// 经 QueryInterface 校验各对象，并冒烟测试 Signal/Wait（W0.4）。
func createQueueAllocatorFence(device unsafe.Pointer) (*queueAllocatorFence, error) {
	queueDesc := d3d12CommandQueueDesc{Type: d3d12CommandListTypeDirect}
	queue, err := deviceCreateCommandQueue(device, &queueDesc)
	if err != nil {
		return nil, fmtErr("CreateCommandQueue", err)
	}
	if queue == nil {
		return nil, fmt.Errorf("d3d12: CreateCommandQueue returned nil")
	}
	if _, err := mustQI(queue, &iidID3D12CommandQueue, "ID3D12CommandQueue"); err != nil {
		release(queue)
		return nil, err
	}

	alloc, err := deviceCreateCommandAllocator(device, d3d12CommandListTypeDirect)
	if err != nil {
		release(queue)
		return nil, fmtErr("CreateCommandAllocator", err)
	}
	if alloc == nil {
		release(queue)
		return nil, fmt.Errorf("d3d12: CreateCommandAllocator returned nil")
	}
	if _, err := mustQI(alloc, &iidID3D12CommandAllocator, "ID3D12CommandAllocator"); err != nil {
		release(alloc)
		release(queue)
		return nil, err
	}
	if err := allocatorReset(alloc); err != nil {
		release(alloc)
		release(queue)
		return nil, fmtErr("Reset(CommandAllocator)", err)
	}

	fence, err := deviceCreateFence(device, 0, d3d12FenceFlagNone)
	if err != nil {
		release(alloc)
		release(queue)
		return nil, fmtErr("CreateFence", err)
	}
	if fence == nil {
		release(alloc)
		release(queue)
		return nil, fmt.Errorf("d3d12: CreateFence returned nil")
	}
	if _, err := mustQI(fence, &iidID3D12Fence, "ID3D12Fence"); err != nil {
		release(fence)
		release(alloc)
		release(queue)
		return nil, err
	}
	if v := fenceGetCompletedValue(fence); v != 0 {
		release(fence)
		release(alloc)
		release(queue)
		return nil, fmt.Errorf("d3d12: Fence initial completed value=%d, want 0", v)
	}

	eh, _, err2 := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateEventW").Call(0, 0, 0, 0)
	if eh == 0 {
		release(fence)
		release(alloc)
		release(queue)
		return nil, fmt.Errorf("d3d12: CreateEventW: %v", err2)
	}

	out := &queueAllocatorFence{
		queue:      queue,
		allocator:  alloc,
		fence:      fence,
		fenceEvent: eh,
	}

	// 冒烟：Signal(1) + wait —— 在无命令列表时验证 Queue/Fence 接线。
	const signalValue uint64 = 1
	if err := queueSignal(queue, fence, signalValue); err != nil {
		out.releaseAll()
		return nil, fmtErr("CommandQueue::Signal", err)
	}
	if err := fenceSetEventOnCompletion(fence, signalValue, eh); err != nil {
		out.releaseAll()
		return nil, fmtErr("Fence::SetEventOnCompletion", err)
	}
	wait := syscall.NewLazyDLL("kernel32.dll").NewProc("WaitForSingleObject")
	wr, _, _ := wait.Call(eh, 5000) // 5 秒超时
	if wr != 0 {                    // WAIT_OBJECT_0 == 0
		out.releaseAll()
		return nil, fmt.Errorf("d3d12: WaitForSingleObject after Signal: status=0x%X", wr)
	}
	if v := fenceGetCompletedValue(fence); v < signalValue {
		out.releaseAll()
		return nil, fmt.Errorf("d3d12: Fence completed=%d, want >= %d", v, signalValue)
	}

	return out, nil
}

func mustQI(obj unsafe.Pointer, iid *guid, name string) (unsafe.Pointer, error) {
	qi, err := queryInterface(obj, iid)
	if err != nil {
		return nil, fmt.Errorf("d3d12: QI(%s): %w", name, err)
	}
	release(qi)
	return obj, nil
}
