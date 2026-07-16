//go:build windows

package d3d12

import (
	"syscall"
	"testing"
	"unsafe"

	"github.com/liuqi0826/common/platform/dl"
)

// TestCOMCallingConvention 为 W0.1：验证虚表槽位 + Syscall thiscall
// （x64 上 RCX=this）可对真实 DXGI factory 工作。
func TestCOMCallingConvention(t *testing.T) {
	dxgi, err := dl.Open("dxgi.dll")
	if err != nil {
		t.Fatal(err)
	}
	defer dxgi.Close()

	createFactory2, err := dxgi.Sym("CreateDXGIFactory2")
	if err != nil {
		t.Fatal(err)
	}

	var factory unsafe.Pointer
	r, _, _ := syscall.Syscall6(
		createFactory2, 3,
		0,
		uintptr(unsafe.Pointer(&iidIDXGIFactory2)),
		uintptr(unsafe.Pointer(&factory)),
		0, 0, 0,
	)
	if err := hresult(r); err != nil {
		t.Fatalf("CreateDXGIFactory2: %v", err)
	}
	if factory == nil {
		t.Fatal("nil factory")
	}
	defer release(factory)

	t.Run("vtbl_layout", func(t *testing.T) {
		u := (*iunknown)(factory)
		if u.vtbl == nil {
			t.Fatal("nil vtbl")
		}
		// 前三个槽位必须与类型化的 IUnknown 方法一致。
		if slot(factory, 0) != u.vtbl.QueryInterface {
			t.Fatalf("slot0 QueryInterface mismatch: %x vs %x", slot(factory, 0), u.vtbl.QueryInterface)
		}
		if slot(factory, 1) != u.vtbl.AddRef {
			t.Fatalf("slot1 AddRef mismatch: %x vs %x", slot(factory, 1), u.vtbl.AddRef)
		}
		if slot(factory, 2) != u.vtbl.Release {
			t.Fatalf("slot2 Release mismatch: %x vs %x", slot(factory, 2), u.vtbl.Release)
		}
	})

	t.Run("addref_release_refcount", func(t *testing.T) {
		afterAdd := addRef(factory)
		if afterAdd < 2 {
			t.Fatalf("AddRef returned %d, want >= 2", afterAdd)
		}
		afterRel := release(factory)
		if afterRel != afterAdd-1 {
			t.Fatalf("Release returned %d, want %d", afterRel, afterAdd-1)
		}
		again := addRef(factory)
		if again != afterRel+1 {
			t.Fatalf("second AddRef returned %d, want %d", again, afterRel+1)
		}
		_ = release(factory)
	})

	t.Run("call_vs_direct_syscall", func(t *testing.T) {
		fn := slot(factory, 1) // AddRef
		viaCall, err := call(fn, uintptr(factory))
		if err != nil {
			t.Fatal(err)
		}
		viaSys, _, _ := syscall.Syscall(fn, 1, uintptr(factory), 0, 0)
		// 两者都已加引用；两边都 Release 回滚。
		_ = release(factory)
		_ = release(factory)
		if viaCall == 0 || viaSys == 0 {
			t.Fatalf("AddRef returned 0 (call=%d syscall=%d)", viaCall, viaSys)
		}
		// viaSys 应为 viaCall+1，因为 call 先执行。
		if uint32(viaSys) != uint32(viaCall)+1 {
			t.Fatalf("inconsistent AddRef: call=%d syscall=%d", viaCall, viaSys)
		}
	})

	t.Run("query_interface_iunknown", func(t *testing.T) {
		// IUnknown 的 IID
		iidUnknown := guid{0x00000000, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
		out, err := queryInterface(factory, &iidUnknown)
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Fatal("QI returned nil")
		}
		// QI 会 AddRef；释放多余引用。
		n := release(out)
		if n == 0 {
			t.Fatal("factory freed unexpectedly after QI Release")
		}
	})

	t.Run("query_interface_factory1", func(t *testing.T) {
		out, err := queryInterface(factory, &iidIDXGIFactory1)
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Fatal("QI Factory1 returned nil")
		}
		_ = release(out)
	})
}
