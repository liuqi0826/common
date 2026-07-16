//go:build windows

package d3d12

import (
	"fmt"
	"syscall"
	"unsafe"
)

// nativeDevice 是一次成功的 D3D12CreateDevice 探测结果（W0.3）。
type nativeDevice struct {
	ptr          unsafe.Pointer
	featureLevel uint32
	nodeCount    uint32
	rtvInc       uint32
}

// featureLevelsHighToLow 按从高到低顺序探测可用的最高功能级别。
var featureLevelsHighToLow = []uint32{
	d3dFeatureLevel12_2,
	d3dFeatureLevel12_1,
	d3dFeatureLevel12_0,
	d3dFeatureLevel11_1,
	d3dFeatureLevel11_0,
}

func featureLevelName(level uint32) string {
	switch level {
	case d3dFeatureLevel12_2:
		return "12_2"
	case d3dFeatureLevel12_1:
		return "12_1"
	case d3dFeatureLevel12_0:
		return "12_0"
	case d3dFeatureLevel11_1:
		return "11_1"
	case d3dFeatureLevel11_0:
		return "11_0"
	default:
		return fmt.Sprintf("0x%X", level)
	}
}

// createNativeDevice 创建 ID3D12Device，经 QueryInterface 校验，
// 并读取 NodeCount 与 RTV 描述符步长（W0.3 验收项）。
func createNativeDevice(createDeviceFn uintptr, adapter unsafe.Pointer) (*nativeDevice, error) {
	var lastErr error
	for _, level := range featureLevelsHighToLow {
		var device unsafe.Pointer
		r, _, _ := syscall.Syscall6(createDeviceFn, 4,
			uintptr(adapter),
			uintptr(level),
			uintptr(unsafe.Pointer(&iidID3D12Device)),
			uintptr(unsafe.Pointer(&device)),
			0, 0,
		)
		if err := hresult(r); err != nil {
			lastErr = err
			continue
		}
		if device == nil {
			lastErr = fmt.Errorf("nil device pointer")
			continue
		}

		// 确认对象确实是 ID3D12Device。
		qi, err := queryInterface(device, &iidID3D12Device)
		if err != nil {
			release(device)
			return nil, fmt.Errorf("d3d12: QI(ID3D12Device) after create (FL %s): %w", featureLevelName(level), err)
		}
		release(qi) // QI 会 AddRef；释放多余引用。

		nodeCount, _ := call(slot(device, idxDeviceGetNodeCount), uintptr(device))
		if nodeCount == 0 {
			release(device)
			return nil, fmt.Errorf("d3d12: GetNodeCount returned 0 after create (FL %s)", featureLevelName(level))
		}

		rtvInc := deviceGetDescriptorHandleIncrementSize(device, d3d12DescriptorHeapTypeRTV)
		if rtvInc == 0 {
			release(device)
			return nil, fmt.Errorf("d3d12: GetDescriptorHandleIncrementSize(RTV)=0 (FL %s)", featureLevelName(level))
		}

		return &nativeDevice{
			ptr:          device,
			featureLevel: level,
			nodeCount:    uint32(nodeCount),
			rtvInc:       rtvInc,
		}, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no feature level succeeded")
	}
	return nil, fmt.Errorf("d3d12: D3D12CreateDevice: %w", lastErr)
}
