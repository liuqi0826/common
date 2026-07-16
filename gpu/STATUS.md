# gpu 项目工作归纳

> 更新日期：2026-07-14  
> 模块：`gpu`（纯 Go · 无 CGO · 无非官方第三方库）  
> 目标：对齐 WebGPU 的跨平台图形 API + 自带窗口

---

## 1. 目标与约束

| 项 | 约定 |
|----|------|
| 语言 / 依赖 | 仅标准库 + 系统动态库 / WASM `syscall/js` |
| 禁止 | CGO、非官方第三方图形库 |
| 后端 | Windows **D3D12**、Linux/Windows **Vulkan**、macOS **Metal**、浏览器 **WebGPU** |
| 窗口 | Win32 / X11 / Cocoa / Canvas |
| 用户选型 | **1C** 尽量对齐完整 WebGPU + **2A** 库自带窗口 |
| 构建 | `$env:CGO_ENABLED=0`（必须） |

执行原则：**一次只做一个可验收子任务**；明细见 [`PLAN.md`](PLAN.md)。

---

## 2. 一句话结论

四端最小可运行路径已打通：公共 API 三角 + 顶点/BindGroup/Compute 在主要后端就绪；D3D12 已覆盖 Depth/Stencil/MSAA/Query；Vulkan/Metal 已覆盖 Occlusion + Timestamp Query；WASM 已到 Compute。剩余主要是 **Linux arm64 trampoline** 与 **Metal/WASM 实机（浏览器）验收**。

---

## 3. 目录结构

```
gpu/
  webgpu/           # 公共 WebGPU 风格 API + 验收测试
  wgsl/             # WGSL 解析 → IR → HLSL / MSL / SPIR-V
  examples/
    clear/          # 清屏
    triangle/       # 内置顶点三角
    vertex/         # 顶点缓冲
    uniform/        # Uniform BindGroup
    indexed/        # 索引绘制（Metal 未做）
    compute/        # Compute + Map 读回
    timestamp/      # Timestamp Query
  internal/
    hal/            # 后端接口（打破 backend↔平台 import cycle）
    backend/        # 按 GOOS / GPU_BACKEND 选择后端
    d3d12/          # Windows D3D12
    vulkan/         # Vulkan（Win32 + X11）
    metal/          # Metal（objc msgSend）
    wasmgpu/        # 浏览器 navigator.gpu

# 仓库根（窗口与共享 FFI 已迁出 gpu/）
system/window/      # 跨平台窗口（Win32 / X11 / Cocoa / Canvas）
platform/dl/        # 无 CGO 动态库加载（Linux amd64 C ABI trampoline）
```

---

## 4. 能力矩阵（按后端）

图例：✅ 本机绿测 · 🔬 交叉编译通过、实机/浏览器待跑 · — 不适用/未做

| 能力 | D3D12 | Vulkan | Metal | WASM |
|------|:-----:|:------:|:-----:|:----:|
| Instance / Adapter / Device | ✅ | ✅ | 🔬 | 🔬 |
| Surface 清屏 + Present | ✅ | ✅ | 🔬 | 🔬 |
| 公共 API 三角 | ✅ | ✅ | 🔬 | 🔬 |
| 顶点缓冲 | ✅ | ✅ | 🔬 | 🔬 |
| BindGroup / Uniform | ✅ | ✅ | 🔬 | 🔬 |
| Indexed Draw | ✅ | ✅ | — | — |
| Compute + Map 读回 | ✅ | ✅ | 🔬 | 🔬 |
| Occlusion Query | ✅ | ✅ | 🔬 | — |
| Timestamp Query | ✅ | ✅ | 🔬 | — |
| Depth / Stencil / MSAA | ✅ | 签名占位 | 签名占位 | 签名占位 |
| Limits / ErrorScope | ✅ | Limits ✅ | Limits ✅ | Features/Limits 缓存 ✅ |

后端选择：Windows 默认 D3D12；`GPU_BACKEND=vulkan` 或 `Backends: ["vulkan"]` 强制 Vulkan。

---

## 5. 里程碑总览

```
W0–W2 ✓  D3D12 Device→清屏→三角→公共 API
W3 ✓     WGSL→IR→SPIR-V/MSL/HLSL
L0–L2 ✓  Vulkan Instance→清屏→三角
M0–M2 ✓  Metal Device→清屏→三角
J0–J4 ✓  WASM Adapter→清屏→三角→BindGroup→Compute
N1–N4 ✓  D3D12 顶点/BG/Indexed/Compute
N5–N6/N9–N10 ✓  Vulkan 顶点/BG/Indexed/Compute
N7–N8/N11 ✓  Metal 顶点/BG/Compute（交叉编译）
N12–N14 ✓  Limits + D3D12 Occlusion/Timestamp + ErrorScope
N15–N17 ✓  D3D12 Depth/Stencil/MSAA
N18–N19 ✓  Vulkan Occlusion/Timestamp
N21–N22 ✓  Metal Occlusion/Timestamp（交叉编译）
```

| 编号 | 内容 | 状态 |
|------|------|------|
| W0–W2 | D3D12 COM / SwapChain / PSO / 公共 API 三角 | ✅ |
| W3 | WGSL AST→IR→SPIR-V/MSL/HLSL | ✅ |
| L0–L2 | Vulkan Device + Surface 清屏 + 三角 | ✅ |
| M0–M2 | Metal Device + CAMetalLayer 清屏 + 三角 | ✅🔬 |
| J0–J4 | WASM 清屏 / 三角 / BindGroup / Compute | ✅🔬 |
| N1–N4 | D3D12 顶点 / BindGroup / Indexed / Compute | ✅ |
| N5–N6 / N9–N10 | Vulkan 顶点 / BindGroup / Indexed / Compute | ✅ |
| N7–N8 / N11 | Metal 顶点 / BindGroup / Compute | ✅🔬 |
| N12 | Limits + D3D12 Occlusion Query | ✅ |
| N13 | ErrorScope | ✅ |
| N14 | D3D12 Timestamp Query | ✅ |
| N15–N17 | D3D12 Depth / Stencil / MSAA4 Resolve | ✅ |
| N18–N19 | Vulkan Occlusion / Timestamp Query | ✅ |
| N21–N22 | Metal Occlusion / Timestamp Query | ✅🔬 |

---

## 6. Windows / D3D12

### 6.1 绘制路径

```
WGSL → Parse → LowerIR → LowerHLSL
  → d3dcompiler_47 D3DCompile (vs_5_0 / ps_5_0)
  → Root Signature + Graphics PSO
  → SetPipeline / Draw / Present
```

### 6.2 关键缺陷与修复（保留）

1. **`IID_ID3D12CommandAllocator`** → SDK `{6102DEE4-AF59-4B09-B999-B44D73F09B24}`
2. **`D3D12_DESCRIPTOR_HEAP_TYPE_RTV`**：`4` → **`2`**
3. **`CreateSwapChainForHwnd`**：必须传 **CommandQueue**，不是 Device
4. **`GetCPUDescriptorHandleForHeapStart`**：Win32 C vtable 用 **out 参数**
5. COM / `D3DCompile`：**`syscall.SyscallN`**
6. `ClearDepthStencilView`：g-stack 直调会 AV → **`SyscallN`**（系统栈）+ float bits
7. Barrier/color 等需 **`runtime.KeepAlive`**

### 6.3 本机环境（开发机）

- GPU：NVIDIA GeForce RTX 5070 Ti  
- Feature Level：12_1；Windows SDK：`10.0.26100.0`

---

## 7. WGSL 编译器（`wgsl/`）

| 步骤 | API | 产出 |
|------|-----|------|
| Parse | `Parse` | AST |
| IR | `LowerIR` | 类型化 IR（vs/fs/cs） |
| SPIR-V | `LowerSPIRV` | SPIR-V 1.0（Vulkan） |
| MSL | `LowerMSL` | Metal 源码 |
| HLSL | `LowerHLSL` | HLSL（`D3DCompile`） |

覆盖：三角形着色器子集 + uniform/storage + compute。WASM 后端直接吃浏览器原生 WGSL。

---

## 8. Vulkan

| 能力 | 说明 |
|------|------|
| L0–L2 | Instance/Device、Win32/X11 Surface 清屏、WGSL→SPIR-V 三角 |
| N5–N6 / N9–N10 | 顶点、UBO BindGroup、Indexed、Compute |
| N18 Occlusion | `VkQueryPool`；录制并入 surface `recordClear`；EndRP 后 resolve |
| N19 Timestamp | `VK_QUERY_TYPE_TIMESTAMP`；compute CB stamp→resolve；`timestampPeriod` 绝对偏移 **720** |
| FFI | Windows：`SyscallN`；Linux amd64：`dl.Call` System V trampoline |

主要验收：`TestPublicAPITriangleVulkan`、`TestComputeDispatchVulkan`、`TestOcclusionQueryResolveVulkan`、`TestTimestampQueryResolveVulkan`。

---

## 9. Metal

| 能力 | 说明 |
|------|------|
| M0–M2 | Device/Queue、CAMetalLayer 清屏、WGSL→MSL 三角 |
| N7–N8 / N11 | 顶点、`setFragmentBuffer`、Compute + blit + Map |
| N21 Occlusion | `visibilityResultBuffer` + `Counting`；Present 内采样 + blit Resolve |
| N22 Timestamp | `MTLCounterSampleBuffer`；`sampleCountersInBuffer` + `resolveCounters`；广告 `timestamp-query` |
| FFI | Darwin `dl.Call`（amd64 + arm64）；部分 FP trampoline |

图形命令多为 `Finish` stash → `Surface.Present` 真编码（与 Vulkan deferred 同构）。Windows 上仅交叉编译闸门。

---

## 10. WASM（`internal/wasmgpu`）

| 里程碑 | 内容 |
|--------|------|
| J0–J1 | `navigator.gpu` Adapter/Device；canvas 清屏 |
| J2–J3 | `createRenderPipeline` 三角；BindGroup/Uniform + VBO |
| J4 | `createComputePipeline` / `dispatchWorkgroups`；`copyBufferToBuffer` + `mapAsync` |
| 布局 | HAL `CreateComputePipeline` 支持显式 `PipelineLayout` |

交叉编译：`GOOS=js GOARCH=wasm go test -c`。浏览器实跑待验。

---

## 11. 窗口层

| 平台 | 实现 | 状态 |
|------|------|------|
| Windows | Win32 | ✅ 与 D3D12/Vulkan 联调 |
| Linux | X11 | ✅ 与 Vulkan 联调 |
| macOS | Cocoa / objc | ✅🔬 Metal 联调待实机 |
| WASM | Canvas | ✅🔬 J0–J4 待浏览器 |

---

## 12. 公共 API 与示例

`webgpu`：Instance / Adapter / Device / Queue / Surface / Buffer / ShaderModule / BindGroup* / Render|ComputePipeline / CommandEncoder / QuerySet / ErrorScope …

```powershell
$env:CGO_ENABLED=0
go run ./examples/clear/
go run ./examples/triangle/
go run ./examples/vertex/
go run ./examples/uniform/
go run ./examples/indexed/
go run ./examples/compute/
go run ./examples/timestamp/

$env:GPU_BACKEND="vulkan"
go run ./examples/triangle/
go run ./examples/indexed/
```

---

## 13. 未做 / 待验证

| 项 | 状态 |
|----|------|
| Linux **arm64** `dl.Call` trampoline | ❌ 未做 |
| Metal 实机：N7–N11 / N21–N22 | 🔬 交叉编译 ✅ |
| WASM 浏览器：J0–J4 | 🔬 交叉编译 ✅ |
| Vulkan/Metal/WASM Depth/Stencil/MSAA | ❌ 仅 HAL 签名占位 |
| WASM Occlusion/Timestamp | ❌ |
| Metal Indexed Draw | ❌ |
| 完整 WebGPU 表面（采样器、多 pass、完整异步语义等） | 部分未做 |

---

## 14. 建议下一步

1. **Linux arm64 trampoline**（补齐非 x86 Linux Vulkan/X11）  
2. **实机验收**：macOS Metal；浏览器 WASM  
3. 或按需：Vulkan Depth/MSAA、Metal Indexed、WASM Query

---

## 15. 常用测试命令

```powershell
$env:CGO_ENABLED=0
$env:GOOS="windows"; $env:GOARCH="amd64"

go test ./wgsl/ -count=1
go test ./internal/d3d12/ -count=1
go test ./internal/vulkan/ -count=1
go test ./webgpu/ -run "Triangle|Compute|Occlusion|Timestamp|Depth|Stencil|Multisample" -count=1

$env:GPU_BACKEND="vulkan"
go test ./webgpu/ -run "Vulkan" -v -count=1

# Metal 交叉编译
$env:GOOS="darwin"; $env:GOARCH="arm64"
go test -c ./internal/metal/
go test -c ./webgpu/

# WASM 交叉编译
$env:GOOS="js"; $env:GOARCH="wasm"
go test -c ./internal/wasmgpu/
go test -c ./webgpu/
```

---

## 16. 文档关系

| 文件 | 用途 |
|------|------|
| [`STATUS.md`](STATUS.md) | **本文**：现状归纳与能力矩阵 |
| [`PLAN.md`](PLAN.md) | 分阶段执行计划与历史验收记录 |
| [`README.md`](README.md) | 仓库简介与构建入口 |
