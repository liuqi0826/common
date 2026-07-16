//go:build windows

package d3d12

import (
	"syscall"
	"testing"
	"unsafe"

	"github.com/liuqi0826/common/platform/dl"
)

func TestGUIDsMatchWindowsSDK(t *testing.T) {
	// 取值自 Windows SDK 10.0.26100 的 DEFINE_GUID 行。
	cases := []struct {
		name string
		got  guid
		want string
	}{
		{"IID_ID3D12Device", iidID3D12Device, "{189819F1-1DB6-4B57-BE54-1821339B85F7}"},
		{"IID_ID3D12CommandAllocator", iidID3D12CommandAllocator, "{6102DEE4-AF59-4B09-B999-B44D73F09B24}"},
		{"IID_ID3D12CommandQueue", iidID3D12CommandQueue, "{0EC870A6-5D7E-4C22-8CFC-5BAAE07616ED}"},
		{"IID_ID3D12Fence", iidID3D12Fence, "{0A753DCF-C4D8-4B91-ADF6-BE5A60D95A76}"},
		{"IID_ID3D12GraphicsCommandList", iidID3D12GraphicsCommandList, "{5B160D0F-AC1B-4185-8BA8-B3AE42A5A455}"},
		{"IID_ID3D12DescriptorHeap", iidID3D12DescriptorHeap, "{8EFB471D-616C-4F49-90F7-127BB763FA51}"},
		{"IID_ID3D12Resource", iidID3D12Resource, "{696442BE-A72E-4059-BC79-5B5C98040FAD}"},
		{"IID_IDXGIFactory1", iidIDXGIFactory1, "{770AAE78-F26F-4DBA-A829-253C83D1B387}"},
		{"IID_IDXGIFactory2", iidIDXGIFactory2, "{50C83A1C-E072-4C48-87B0-3630FA36A6D0}"},
		{"IID_IDXGIFactory4", iidIDXGIFactory4, "{1BC6EA02-EF36-464F-BF0C-21CA39E5168A}"},
		{"IID_IDXGIAdapter1", iidIDXGIAdapter1, "{29038F61-3839-4626-91FD-086879011A05}"},
		{"IID_IDXGISwapChain3", iidIDXGISwapChain3, "{94D99BDB-F1F8-4AB0-B236-7DA0170EDAB1}"},
	}
	for _, tc := range cases {
		if got := tc.got.String(); got != tc.want {
			t.Errorf("%s: got %s want %s", tc.name, got, tc.want)
		}
	}
}

func TestVtableIndicesDeviceProbe(t *testing.T) {
	dxgi, err := dl.Open("dxgi.dll")
	if err != nil {
		t.Fatal(err)
	}
	defer dxgi.Close()
	d3d, err := dl.Open("d3d12.dll")
	if err != nil {
		t.Fatal(err)
	}
	defer d3d.Close()

	createFactory2, err := dxgi.Sym("CreateDXGIFactory2")
	if err != nil {
		t.Fatal(err)
	}
	createDevice, err := d3d.Sym("D3D12CreateDevice")
	if err != nil {
		t.Fatal(err)
	}

	var factory unsafe.Pointer
	r, _, _ := syscall.Syscall6(createFactory2, 3, 0, uintptr(unsafe.Pointer(&iidIDXGIFactory2)), uintptr(unsafe.Pointer(&factory)), 0, 0, 0)
	if err := hresult(r); err != nil {
		t.Fatal(err)
	}
	defer release(factory)

	adapter, err := factoryEnumAdapters1(factory, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer release(adapter)

	var device unsafe.Pointer
	r, _, _ = syscall.Syscall6(createDevice, 4,
		uintptr(adapter),
		uintptr(d3dFeatureLevel11_0),
		uintptr(unsafe.Pointer(&iidID3D12Device)),
		uintptr(unsafe.Pointer(&device)),
		0, 0,
	)
	if err := hresult(r); err != nil {
		t.Fatal(err)
	}
	defer release(device)

	nodes, _ := call(slot(device, idxDeviceGetNodeCount), uintptr(device))
	if nodes == 0 {
		t.Fatal("GetNodeCount(slot 7) returned 0 — vtable mismatch")
	}
	t.Logf("GetNodeCount=%d", nodes)

	inc := deviceGetDescriptorHandleIncrementSize(device, d3d12DescriptorHeapTypeRTV)
	if inc == 0 {
		t.Fatal("GetDescriptorHandleIncrementSize(RTV) returned 0 — slot 15 mismatch?")
	}
	t.Logf("RTV increment=%d", inc)

	// 槽位 9 + 修正后的 IID 必须成功（曾是 W0 失败：E_NOINTERFACE）。
	alloc, err := deviceCreateCommandAllocator(device, d3d12CommandListTypeDirect)
	if err != nil {
		t.Fatalf("CreateCommandAllocator: %v", err)
	}
	defer release(alloc)

	queueDesc := d3d12CommandQueueDesc{Type: d3d12CommandListTypeDirect}
	queue, err := deviceCreateCommandQueue(device, &queueDesc)
	if err != nil {
		t.Fatalf("CreateCommandQueue: %v", err)
	}
	defer release(queue)

	fence, err := deviceCreateFence(device, 0, d3d12FenceFlagNone)
	if err != nil {
		t.Fatalf("CreateFence: %v", err)
	}
	defer release(fence)
}
