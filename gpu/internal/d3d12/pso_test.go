//go:build windows

package d3d12

import (
	"context"
	"testing"
	"time"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

func TestCreateGraphicsPipelineState(t *testing.T) {
	inst, err := CreateInstance(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	adapter, err := inst.RequestAdapter(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	dev, err := adapter.RequestDevice(ctx, &hal.DeviceDescriptor{Label: "w2.1"})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Destroy()

	d := dev.(*Device)
	p, err := d.createTrianglePipeline(dxgiFormatB8G8R8A8Unorm)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()

	if p.rootSig == nil {
		t.Fatal("nil root signature")
	}
	if p.pso == nil {
		t.Fatal("nil pipeline state")
	}
	if blobSize(p.vsBlob) == 0 || blobSize(p.psBlob) == 0 {
		t.Fatal("empty shader blobs")
	}

	// 结构布局冒烟：Graphics PSO desc 在 x64 上应为已知 MSVC 尺寸。
	const wantPSODescSize = 0 // 首次成功日志后在下方填写
	_ = wantPSODescSize
	t.Logf("W2.1 OK: rootSig=%p pso=%p vsBytes=%d psBytes=%d psoDescSize=%d",
		p.rootSig, p.pso, blobSize(p.vsBlob), blobSize(p.psBlob), unsafe.Sizeof(d3d12GraphicsPipelineStateDesc{}))
}

func TestCompileTriangleHLSL(t *testing.T) {
	vs, err := compileHLSL(triangleHLSL, "VSMain", "vs_5_0")
	if err != nil {
		t.Fatal(err)
	}
	defer release(vs)
	ps, err := compileHLSL(triangleHLSL, "PSMain", "ps_5_0")
	if err != nil {
		t.Fatal(err)
	}
	defer release(ps)
	if blobSize(vs) < 32 || blobSize(ps) < 32 {
		t.Fatalf("unexpected blob sizes vs=%d ps=%d", blobSize(vs), blobSize(ps))
	}
}
