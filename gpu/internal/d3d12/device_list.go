//go:build windows

package d3d12

import (
	"fmt"
	"unsafe"
)

// createClosedCommandList 创建直接图形命令列表并关闭，
// 以便后续 Reset（W0.5 准备）。
func createClosedCommandList(device, allocator unsafe.Pointer) (unsafe.Pointer, error) {
	list, err := deviceCreateCommandList(device, 0, d3d12CommandListTypeDirect, allocator, nil)
	if err != nil {
		return nil, fmtErr("CreateCommandList", err)
	}
	if list == nil {
		return nil, fmt.Errorf("d3d12: CreateCommandList returned nil")
	}
	if _, err := mustQI(list, &iidID3D12GraphicsCommandList, "ID3D12GraphicsCommandList"); err != nil {
		release(list)
		return nil, err
	}
	if err := listClose(list); err != nil {
		release(list)
		return nil, fmtErr("Close(CommandList)", err)
	}
	return list, nil
}

// executeEmptyCommandList 不录制任何绘制：Reset → Close → Execute → Signal → Wait。
// 这是 W0.5 的 GPU 提交冒烟测试。
func (this *Device) executeEmptyCommandList() error {
	if this == nil || this.list == nil || this.allocator == nil || this.queueObj == nil {
		return fmt.Errorf("d3d12: device submission objects missing")
	}
	if err := this.waitGPU(); err != nil {
		return fmtErr("waitGPU(before empty submit)", err)
	}
	if err := allocatorReset(this.allocator); err != nil {
		return fmtErr("Reset(CommandAllocator)", err)
	}
	if err := listReset(this.list, this.allocator, nil); err != nil {
		return fmtErr("Reset(CommandList)", err)
	}
	// 未录制任何命令 —— 空列表仍可合法 Close/Execute。
	if err := listClose(this.list); err != nil {
		return fmtErr("Close(CommandList)", err)
	}
	queueExecuteCommandLists(this.queueObj, []unsafe.Pointer{this.list})
	this.fenceValue++
	if err := queueSignal(this.queueObj, this.fence, this.fenceValue); err != nil {
		return fmtErr("Signal(after Execute)", err)
	}
	if err := this.waitGPU(); err != nil {
		return fmtErr("waitGPU(after empty submit)", err)
	}
	if v := fenceGetCompletedValue(this.fence); v < this.fenceValue {
		return fmt.Errorf("d3d12: fence completed=%d want >= %d after empty Execute", v, this.fenceValue)
	}
	return nil
}
