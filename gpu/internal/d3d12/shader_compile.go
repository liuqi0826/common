//go:build windows

package d3d12

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/liuqi0826/common/platform/dl"
)

// ID3DBlob 虚表：QI=0 AddRef=1 Release=2 GetBufferPointer=3 GetBufferSize=4
func blobPointer(blob unsafe.Pointer) unsafe.Pointer {
	r, _ := call(slot(blob, 3), uintptr(blob))
	return unsafe.Pointer(r)
}

func blobSize(blob unsafe.Pointer) uintptr {
	r, _ := call(slot(blob, 4), uintptr(blob))
	return r
}

func blobBytes(blob unsafe.Pointer) []byte {
	if blob == nil {
		return nil
	}
	p := blobPointer(blob)
	n := blobSize(blob)
	if p == nil || n == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(p), n)
}

func blobErrorText(blob unsafe.Pointer) string {
	b := blobBytes(blob)
	if len(b) == 0 {
		return ""
	}
	// 编译器消息为 ASCII/UTF-8 C 字符串
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

func cString(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}

// compileHLSL 通过系统 d3dcompiler_47.dll 编译 HLSL（无第三方 Go 依赖）。
func compileHLSL(source, entry, target string) (unsafe.Pointer, error) {
	lib, err := dl.Open("d3dcompiler_47.dll")
	if err != nil {
		return nil, fmt.Errorf("d3d12: open d3dcompiler_47.dll: %w", err)
	}
	// 进程生命周期内保持库加载；关闭会使 D3DCompile 失效。
	fn, err := lib.Sym("D3DCompile")
	if err != nil {
		return nil, fmt.Errorf("d3d12: D3DCompile: %w", err)
	}

	src := []byte(source)
	entryC := cString(entry)
	targetC := cString(target)
	nameC := cString("gpu_shader")

	var code, errBlob unsafe.Pointer
	const (
		d3dcompileDebug              = 1 << 0
		d3dcompileSkipOptimization   = 1 << 2
		d3dcompileEnableStrictness   = 1 << 11
		d3dcompilePackMatrixRowMajor = 1 << 3
	)
	flags := uintptr(d3dcompileEnableStrictness)

	r, _ := call(fn,
		uintptr(unsafe.Pointer(&src[0])),
		uintptr(len(src)),
		uintptr(unsafe.Pointer(&nameC[0])),
		0, // 宏定义（defines）
		0, // 包含处理器（include）
		uintptr(unsafe.Pointer(&entryC[0])),
		uintptr(unsafe.Pointer(&targetC[0])),
		flags,
		0, // flags2
		uintptr(unsafe.Pointer(&code)),
		uintptr(unsafe.Pointer(&errBlob)),
	)
	runtime.KeepAlive(src)
	runtime.KeepAlive(entryC)
	runtime.KeepAlive(targetC)
	runtime.KeepAlive(nameC)

	if err := hresult(r); err != nil {
		msg := blobErrorText(errBlob)
		release(errBlob)
		if msg != "" {
			return nil, fmt.Errorf("d3d12: D3DCompile(%s/%s): %w: %s", entry, target, err, msg)
		}
		return nil, fmt.Errorf("d3d12: D3DCompile(%s/%s): %w", entry, target, err)
	}
	release(errBlob)
	if code == nil {
		return nil, fmt.Errorf("d3d12: D3DCompile returned nil blob")
	}
	return code, nil
}
