# gpu

纯 Go 跨平台 WebGPU 风格图形层（无 CGO、无非官方第三方依赖）。

仓库模块：`github.com/liuqi0826/common`，本目录为子包 `gpu/`。

## 平台后端

| 平台 | 图形 API | 窗口 | 状态 |
|------|----------|------|------|
| Windows | Direct3D 12 | Win32 | 三角 / 顶点 / BindGroup / Compute / Depth·Stencil·MSAA / Query |
| Windows / Linux | Vulkan | Win32 / X11 | 三角 / 顶点 / BindGroup / Indexed / Compute / Occlusion·Timestamp |
| macOS | Metal | Cocoa (objc) | 三角 / 顶点 / BindGroup / Compute / Occlusion·Timestamp（交叉编译；实机待跑） |
| WASM | 浏览器 WebGPU | Canvas | J0–J4 清屏→三角→BindGroup→Compute（交叉编译；浏览器待跑） |

## 包结构

- `webgpu` — 对齐 WebGPU 规范的公共 API（`CreateInstance` 等）
- `wgsl` — WGSL → IR → HLSL / MSL / SPIR-V
- `internal/hal` + `internal/backend` — 后端抽象与选型
- `internal/{d3d12,vulkan,metal,wasmgpu}` — 平台后端
- 窗口：仓库 [`system/window`](../system/window/)（Win32 / X11 / Cocoa / Canvas）
- 动态库：仓库 [`platform/dl`](../platform/dl/)
- `examples/` — 独立示例

| 示例 | 内容 |
|------|------|
| `clear` / `triangle` | 清屏 / 内置顶点三角 |
| `vertex` | 顶点缓冲 `@location(0)` |
| `uniform` | VBO + Uniform BindGroup |
| `indexed` | 索引四边形（Metal 未实现） |
| `compute` | 无窗口 Compute → Map 读回 |
| `timestamp` | 双 Timestamp + Resolve（需 `timestamp-query`） |

## 构建与运行

在仓库根目录执行（推荐）：

```powershell
$env:CGO_ENABLED=0

go test ./gpu/wgsl/
go test ./gpu/internal/d3d12/
go test ./gpu/internal/vulkan/

go run ./gpu/examples/clear
go run ./gpu/examples/triangle
go run ./gpu/examples/vertex
go run ./gpu/examples/uniform
go run ./gpu/examples/indexed
go run ./gpu/examples/compute
go run ./gpu/examples/timestamp

# 强制 Vulkan
$env:GPU_BACKEND="vulkan"
go run ./gpu/examples/triangle
```

在本目录内执行时去掉 `gpu/` 前缀即可，例如 `go run ./examples/triangle`。

交叉编译：

```powershell
# Metal
$env:GOOS="darwin"; $env:GOARCH="arm64"; go test -c ./gpu/internal/metal/

# WASM
$env:GOOS="js"; $env:GOARCH="wasm"; go test -c ./gpu/internal/wasmgpu/
```

## 最小示例

```go
win := &window.Window{}
if err := win.Constructor(window.Config{Title: "demo", Width: 800, Height: 600}); err != nil {
    log.Fatal(err)
}
window.DefaultManager().Attach(win)
inst, err := webgpu.CreateInstance(nil)
adapter, err := inst.RequestAdapter(ctx, nil)
device, err := adapter.RequestDevice(ctx, nil)
// ... Encode / Submit / Present
```

## 文档

- [`STATUS.md`](STATUS.md) — 能力矩阵、未做项与测试命令
- [`PLAN.md`](PLAN.md) — 分阶段计划与历史验收
- 仓库总览：[`../README.md`](../README.md)
