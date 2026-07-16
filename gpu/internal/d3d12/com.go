//go:build windows

package d3d12

import (
	"fmt"
	"syscall"
	"unsafe"
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

func (this guid) String() string {
	return fmt.Sprintf("{%08X-%04X-%04X-%02X%02X-%02X%02X%02X%02X%02X%02X}",
		this.Data1, this.Data2, this.Data3,
		this.Data4[0], this.Data4[1], this.Data4[2], this.Data4[3], this.Data4[4], this.Data4[5], this.Data4[6], this.Data4[7])
}

var (
	// GUID 来自 Windows SDK 10.0.26100 的 um/d3d12.h 与 shared/dxgi*.h（DEFINE_GUID）。
	iidIDXGIFactory1      = guid{0x770aae78, 0xf26f, 0x4dba, [8]byte{0xa8, 0x29, 0x25, 0x3c, 0x83, 0xd1, 0xb3, 0x87}}
	iidIDXGIFactory2      = guid{0x50c83a1c, 0xe072, 0x4c48, [8]byte{0x87, 0xb0, 0x36, 0x30, 0xfa, 0x36, 0xa6, 0xd0}}
	iidIDXGIFactory4      = guid{0x1bc6ea02, 0xef36, 0x464f, [8]byte{0xbf, 0x0c, 0x21, 0xca, 0x39, 0xe5, 0x16, 0x8a}}
	iidIDXGIAdapter1      = guid{0x29038f61, 0x3839, 0x4626, [8]byte{0x91, 0xfd, 0x08, 0x68, 0x79, 0x01, 0x1a, 0x05}}
	iidID3D12Device       = guid{0x189819f1, 0x1db6, 0x4b57, [8]byte{0xbe, 0x54, 0x18, 0x21, 0x33, 0x9b, 0x85, 0xf7}}
	iidID3D12CommandQueue = guid{0x0ec870a6, 0x5d7e, 0x4c22, [8]byte{0x8c, 0xfc, 0x5b, 0xaa, 0xe0, 0x76, 0x16, 0xed}}
	// 注意：较旧的网络示例常写 af12-4506… —— 该 GUID 对当前 SDK 不正确。
	iidID3D12CommandAllocator    = guid{0x6102dee4, 0xaf59, 0x4b09, [8]byte{0xb9, 0x99, 0xb4, 0x4d, 0x73, 0xf0, 0x9b, 0x24}}
	iidID3D12GraphicsCommandList = guid{0x5b160d0f, 0xac1b, 0x4185, [8]byte{0x8b, 0xa8, 0xb3, 0xae, 0x42, 0xa5, 0xa4, 0x55}}
	iidID3D12Fence               = guid{0x0a753dcf, 0xc4d8, 0x4b91, [8]byte{0xad, 0xf6, 0xbe, 0x5a, 0x60, 0xd9, 0x5a, 0x76}}
	iidID3D12DescriptorHeap      = guid{0x8efb471d, 0x616c, 0x4f49, [8]byte{0x90, 0xf7, 0x12, 0x7b, 0xb7, 0x63, 0xfa, 0x51}}
	iidID3D12Resource            = guid{0x696442be, 0xa72e, 0x4059, [8]byte{0xbc, 0x79, 0x5b, 0x5c, 0x98, 0x04, 0x0f, 0xad}}
	iidIDXGISwapChain3           = guid{0x94d99bdb, 0xf1f8, 0x4ab0, [8]byte{0xb2, 0x36, 0x7d, 0xa0, 0x17, 0x0e, 0xda, 0xb1}}
	iidID3D12RootSignature       = guid{0xc54a6b66, 0x72df, 0x4ee8, [8]byte{0x8b, 0xe5, 0xa9, 0x46, 0xa1, 0x42, 0x92, 0x14}}
	iidID3D12PipelineState       = guid{0x765a30f3, 0xf624, 0x4c6f, [8]byte{0xa8, 0x28, 0xac, 0xe9, 0x48, 0x62, 0x24, 0x45}}
	iidID3D12QueryHeap           = guid{0x0d9658ae, 0xed45, 0x469e, [8]byte{0xa6, 0x1d, 0x97, 0x0e, 0xc5, 0x83, 0xca, 0xb4}}
	iidID3DBlob                  = guid{0x8ba5fb08, 0x5195, 0x40e2, [8]byte{0xac, 0x58, 0x0d, 0x98, 0x9c, 0x3a, 0x01, 0x02}}
)

type iunknown struct {
	vtbl *iunknownVtbl
}

type iunknownVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
}

// release 调用 IUnknown::Release，返回调用后的引用计数。
// 在 x64 Windows 上，COM 使用 Microsoft ABI（RCX = this）；syscall.Syscall 与之匹配。
func release(obj unsafe.Pointer) uint32 {
	if obj == nil {
		return 0
	}
	r, _ := call(slot(obj, 2), uintptr(obj))
	return uint32(r)
}

// addRef 调用 IUnknown::AddRef，返回调用后的引用计数。
func addRef(obj unsafe.Pointer) uint32 {
	if obj == nil {
		return 0
	}
	r, _ := call(slot(obj, 1), uintptr(obj))
	return uint32(r)
}

func hresult(r uintptr) error {
	hr := int32(r)
	if hr >= 0 {
		return nil
	}
	return fmt.Errorf("HRESULT 0x%08X", uint32(hr))
}

func call(fn uintptr, args ...uintptr) (uintptr, error) {
	if fn == 0 {
		return 0, fmt.Errorf("d3d12: nil function pointer")
	}
	r, _, err := syscall.SyscallN(fn, args...)
	_ = err // Windows COM 用 r 中的 HRESULT，而非 errno
	return r, nil
}

func vtbl(obj unsafe.Pointer) uintptr {
	return *(*uintptr)(obj)
}

func slot(obj unsafe.Pointer, index int) uintptr {
	return *(*uintptr)(unsafe.Pointer(vtbl(obj) + uintptr(index)*unsafe.Sizeof(uintptr(0))))
}

func utf16ToString(u []uint16) string {
	for i, c := range u {
		if c == 0 {
			return syscall.UTF16ToString(u[:i])
		}
	}
	return syscall.UTF16ToString(u)
}
