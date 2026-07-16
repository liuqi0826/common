# 细分执行计划（修订版）

> 原则：**一次只做一个可验证任务**；每步有明确验收标准；不通过不进入下一步。  
> **现状总览见 [`STATUS.md`](STATUS.md)**（2026-07-14 归纳）。

---

## 现状快照（2026-07-14）

| 项 | 状态 |
|----|------|
| 公共 API / window / dl / wgsl | ✅；WGSL → HLSL/MSL/SPIR-V |
| D3D12 | ✅ Device→清屏→三角→顶点/BG/Indexed/Compute→Depth/Stencil/MSAA→Query |
| Vulkan | ✅ L0–L2 + 顶点/BG/Indexed/Compute + Occlusion/Timestamp |
| Metal | ✅🔬 M0–M2 + 顶点/BG/Compute + Occlusion/Timestamp（交叉编译；实机待跑） |
| WASM | ✅🔬 J0–J4 清屏→三角→BindGroup→Compute（交叉编译；浏览器待跑） |
| 下一步 | Linux arm64 trampoline；或 Metal/WASM 实机验收 |

---

## 阶段 W0 — 诊断与修通 Device（阻塞一切）

每个子任务独立提交式完成，验收用 `go test` 或小 `main`。

### W0.1 确认 COM 调用约定
- **做**：核对 `slot`/`call`/`SyscallN` 对 COM thiscall 是否正确（x64：RCX=this）。
- **验收**：写 `internal/d3d12/com_test.go`，对已知对象 `AddRef`/`Release` 往返，引用计数变化符合预期。
- **产出**：`com.go` 调用约定无误，或修到无误。

### W0.2 核对 GUID 与 vtable 索引表
- **做**：对照官方 `d3d12.h` / DXGI 头文件，逐项核对：
  - `IID_ID3D12Device`、`IID_IDXGIFactory2`
  - `CreateCommandQueue` / `CreateCommandAllocator` / `CreateFence` 的 vtable slot
- **验收**：索引表旁注释注明「相对 IUnknown 的 0-based 槽位」；与头文件一致。
- **产出**：修正 `api.go` 中错误常量（当前嫌疑：槽位或 QI 目标接口版本不对）。

### W0.3 修通 `D3D12CreateDevice` → 可用 Device
- **做**：确认创建后指针可 `QueryInterface(IID_ID3D12Device)`；打印 Feature Level / NodeCount。
- **验收**：`RequestDevice` 返回非 nil Device，且对 Device 调用 `GetDescriptorHandleIncrementSize(RTV)` 成功（HRESULT≥0）。
- **产出**：`device_test.go` 通过。

### W0.4 修通 CommandQueue + CommandAllocator + Fence
- **做**：按序创建 Queue → Allocator → Fence；错误信息带 HRESULT 与步骤名。
- **验收**：`TestRequestDeviceBasics` 全绿（不再出现 0x80004002）。
- **产出**：稳定的 `Adapter.RequestDevice`。

### W0.5 修通 CommandList + Reset/Close/Execute
- **做**：`CreateCommandList` → `Close` → `ExecuteCommandLists` → `Signal`/`Wait`。
- **验收**：空 command list 可提交且 fence 完成。
- **产出**：最小 GPU 提交闭环（尚无绘制）。

---

## 阶段 W1 — 窗口 Surface 真实呈现

### W1.1 SwapChain for HWND
- **做**：`CreateSwapChainForHwnd`（Factory2）+ `GetBuffer` + RTV heap。
- **验收**：配置 Surface 后 `GetCurrentTexture` 返回真实 backbuffer 包装。
- **依赖**：W0.4、现有 `window` HWND。

### W1.2 Barrier + ClearRenderTargetView + Present
- **做**：Present→RT → Clear(颜色) → RT→Present → Present(1,0)。
- **验收**：`examples/clear` 窗口可见指定清屏色（非黑闪退）；跑 ≥60 帧无 HRESULT 错误。
- **产出**：里程碑「真实清屏」完成。

### W1.3 Resize
- **做**：`ResizeBuffers` + 重建 RTV；处理 `ResizeEvent`。
- **验收**：拖拽窗口后仍能清屏，无 DXGI_ERROR_INVALID_CALL。

---

## 阶段 W2 — 三角形（仍限 Windows）

### W2.1 根签名 + PSO 空壳（硬编码 VS/PS 字节码或 MSL 前先 DXBC）
- 说明：完整 WGSL→DXIL 另开阶段；本步允许 **内嵌最小 DXBC/DXIL** 只为验证管线（不引入第三方库；字节码可为自研汇编或手写常量数组）。
- **验收**：PSO 创建成功。

### W2.2 顶点缓冲 + Draw(3)
- **验收**：窗口出现彩色三角。

### W2.3 接入 `webgpu` RenderPipeline/Buffer 路径 ✓
- **验收**：`examples/triangle` 只用公共 API（着色器暂可走「预编译字节码」扩展字段或临时 `ShaderModule` 后端私有路径并注明）。
- **完成**：公共 API 路径已通；D3D12 暂用固定 HLSL 三角形 PSO 对应 WGSL 模块（完整 WGSL→DXIL = W3）。

---

## 阶段 W3 — WGSL 最小可用（与绘制解耦）

### W3.1 解析器覆盖三角形着色器 AST ✓
- **完成**（2026-07-12）：词法含 `<`/`>`/`-`；AST 含 Attribute / TypeExpr / Stmt / Expr；三角形 WGSL 的 `var`/`return`/`array<>`/`vecNf`/`pos[vi]`/`@builtin`/`@location` 完整落树；`TestParseTriangleShader` 加固 + Validate。
### W3.2 IR（仅 vs/fs、vec/f32、builtin/location）✓
- **完成**（2026-07-12）：`Module.LowerIR()` → 类型化 IR（`IRFunc`/`IRVar`/`IRReturn`/`IRConstruct`/`IRIndex`/`IRFloat`）；解析 `@builtin(vertex_index|position)` 与 `@location`；折叠一元 `-` 常量；`TestLowerIRTriangle` 全绿。
### W3.3 Lower → SPIR-V 子集（为 Vulkan 铺路）✓
- **完成**（2026-07-12）：`IRModule.LowerSPIRV()` 发射 SPIR-V 1.0 二进制（Capability/MemoryModel/EntryPoint Vertex+Fragment、BuiltIn/Location、array+AccessChain、CompositeConstruct、Output Store）；`TestLowerSPIRVTriangle` 通过。
### W3.4 Lower → MSL 文本（为 Metal 铺路）✓
- **完成**（2026-07-12）：`IRModule.LowerMSL()` 发射 Metal 源码（`vertex_id`/`[[position]]`/`[[color(0)]]`、`float2`/`float4`、C 数组初始化）；`TestLowerMSLTriangle` 通过。
### W3.5 Lower → DXIL/DXBC 子集（回替 W2 硬编码）✓
- **完成**（2026-07-12）：`IRModule.LowerHLSL()` 发射可 `D3DCompile` 的 HLSL（`SV_VertexID`/`SV_POSITION`/`SV_TARGET0`、vs_5_0/ps_5_0）；DXBC 由系统 d3dcompiler 生成（不手写 DXIL bitcode）；`TestLowerHLSLTriangle` 通过。

每步单独 `go test ./wgsl/...`，不与窗口联调混在一次改动里。

---

## 阶段 L / M / J — 其它平台（Windows 清屏通过后再开）

每个平台复制同一验收序列，**禁止一次开三个平台**：

1. **L0** Vulkan：Instance/PhysicalDevice/Device ✓
2. **L1** surface + swapchain + clear ✓（Windows Win32 + Linux X11）  
3. **L2** WGSL→SPIR-V → graphics pipeline → `vkCmdDraw(3)` ✓  
4. **M0** objc_msgSend + MTLCreateSystemDefaultDevice ✓  
5. **M1** CAMetalLayer + clear ✓  
6. **M2** WGSL→MSL → PSO → `drawPrimitives` ✓  
7. **J0** `navigator.gpu` requestAdapter/Device（WASM）✓  
8. **J1** canvas configure + clear ✓  

验收均以「本平台 `examples/clear` 可见清屏色」为准。

---

## 阶段 N — 规范补全（最后）

BindGroup、Compute、Query、ErrorScope、Limits 协商等——**仅在至少一平台三角形通过后**按对象拆 PR 式任务，每对象：类型已有 → 后端实现 → 单测/示例。

---

## 立即执行顺序（下次动手只做一条）

```
W0 ✓ → … → L0 ✓ → L1 ✓ → L2 三角形 ✓ → M0 ✓ → M1 ✓ → M2 三角形 ✓ → J0 ✓ → J1 ✓ → N …
```

**W2.1 已完成**：根签名 + PSO。

**W2.2 已完成**（2026-07-12）：
- `SetGraphicsRootSignature` / `SetPipelineState` / `IASetPrimitiveTopology` / `DrawInstanced(3)`
- `Surface.DrawTriangleAndPresent`：清屏 + 彩色三角 + Present
- `TestDrawTriangle60Frames` 全绿；`examples/triangle` 跑通 180 帧
- 着色器仍用 `SV_VertexID`（无顶点缓冲；W2.3 再接公共 API）

**W2.3 已完成**（2026-07-12）：
- `Device.CreateRenderPipeline` → 真实 D3D12 PSO（暂用固定 HLSL/`createTrianglePipeline`；WGSL 源码经公共 API 接受，完整编译属 W3）
- `RenderPass.SetPipeline` / `Draw` → RootSig + PSO + `DrawInstanced`
- `examples/triangle` **仅** `webgpu` + `window`；`TestPublicAPITriangle` 30 帧通过

**W3.1 已完成**（2026-07-12）：
- 三角形 WGSL 完整 AST（属性、模板类型、var/return、call/index/unary）
- `go test ./wgsl/...` 全绿

**W3.2 已完成**（2026-07-12）：
- `LowerIR()`：vs/fs、f32/u32/vecNf/array、builtin/location
- 一元负号折叠为 `IRFloat`；`TestLowerIRTriangle` 通过

**W3.3 已完成**（2026-07-12）：
- `LowerSPIRV()`：Vulkan 可用的三角形 SPIR-V 子集（vs+fs 同模块）
- `TestLowerSPIRVTriangle`：magic/EntryPoint/关键Chain 等操作码校验通过

**W3.4 已完成**（2026-07-12）：
- `LowerMSL()`：三角形 Metal 源码（vs 输出 struct + `[[position]]`，fs `[[color(0)]]`）
- `TestLowerMSLTriangle` 通过

**W3.5 已完成**（2026-07-12）：
- `LowerHLSL()`：WGSL IR → HLSL（DXBC 编译输入），入口名保留 WGSL `vs_main`/`fs_main`
- 可回替 W2 `triangleHLSL` 硬编码；D3D12 接线属后续（本步仅 `./wgsl`）

**CreateRenderPipeline 已接 LowerHLSL**（2026-07-13）：
- D3D12：`WGSL → Parse → LowerIR → LowerHLSL → D3DCompile → PSO`
- `TestPublicAPITriangle` / `examples/triangle` 180 帧通过；W2 `triangleHLSL` 仅保留给旧探针测试

**L0 已完成**（2026-07-13）：`vkCreateInstance` / 枚举物理设备 / `vkCreateDevice` + graphics queue；`TestL0InstanceAdapterDevice`（RTX 5070 Ti）。

**L1 已完成**（2026-07-13，Windows）：Win32 `VkSurfaceKHR` + swapchain + renderpass clear + present；`TestL1ClearAndPresent`；`GPU_BACKEND=vulkan go run ./examples/clear` 120 帧。

**L1 Linux X11 已补全**（2026-07-13）：`vkCreateXlibSurfaceKHR`；`dl.Call` amd64 System V trampoline；`TestL1ClearAndPresentX11`（需 Linux+DISPLAY）。

**M0 已完成**（2026-07-13）：
- Darwin `dl.Call`（amd64/arm64 ccall + dlopen trampoline）
- `MTLCreateSystemDefaultDevice` + `objc_msgSend`（`name` / `newCommandQueue`）
- `TestM0SystemDefaultDevice`（需在 macOS 实机跑）；本机交叉编译 `darwin/amd64`+`darwin/arm64` 通过

**M1 已完成**（2026-07-13）：
- `CAMetalLayer` + `nextDrawable` + render pass clear + `presentDrawable` + `commit`
- FP 消息：`setDrawableSize:` / `setClearColor:`（amd64 指针传结构体；arm64 HFA）
- `TestM1ClearAndPresent`（需 macOS 实机）；交叉编译通过

**J0 已完成**（2026-07-13）：
- `navigator.gpu` → `requestAdapter` / `requestDevice`（`await` Promise）
- Adapter 缓存 `info` / `limits` / `features`；Device `label` + `queue`
- `TestJ0RequestAdapterDevice`（需浏览器 WebGPU）；`GOOS=js GOARCH=wasm` 交叉编译通过

**J1 已完成**（2026-07-13）：
- `getContext("webgpu")` + `configure`（preferred format / canvas size / RENDER_ATTACHMENT）
- `getCurrentTexture` → clear render pass → `queue.submit`（Present 为浏览器合成空操作）
- `TestJ1ClearAndPresent` / `TestJ1GetCurrentTextureSize`（需浏览器 WebGPU）；交叉编译通过

**L2 已完成**（2026-07-13）：
- `LowerSPIRV` → `vkCreateShaderModule` → 空 pipeline layout → `vkCreateGraphicsPipelines`
- `vkCmdSetViewport/Scissor` + `vkCmdBindPipeline` + `vkCmdDraw(3,1,0,0)`
- 修复 `spvOpCompositeConstruct` 操作码（80，非 82）；`spirv-val` 通过
- `TestDrawTriangle30Frames`（Windows + Vulkan）通过

**M2 已完成**（2026-07-13）：
- `LowerMSL` → `newLibraryWithSource:` → `newRenderPipelineStateWithDescriptor:`
- Present 内 `setRenderPipelineState:` + `drawPrimitives:vertexStart:vertexCount:`（三角）
- 修正片元 MSL：`fragment float4 fs_main() [[color(0)]]`
- `TestDrawTriangle30Frames`（需 macOS 实机）；`darwin/amd64|arm64` 交叉编译通过

**Vulkan 公共 API 三角已完成**（2026-07-13）：
- `CreateRenderPipeline`：WGSL → `LowerSPIRV` → 兼容 RenderPass → graphics PSO
- `SetPipeline` / `Draw` → `recordClear` 内 viewport/bind/`vkCmdDraw`
- `Queue.Submit` 空操作（由 `Surface.Present` 带 semaphore 提交）
- `TestPublicAPITriangleVulkan`；`GPU_BACKEND=vulkan go run ./examples/triangle` 180 帧

**Metal 公共 API 三角已完成**（2026-07-13）：
- `CreateRenderPipeline`：WGSL → `LowerMSL` → `newLibraryWithSource` → PSO
- `SetPipeline` / `Draw` → Present 内 `setRenderPipelineState` + `drawPrimitives`
- `TestPublicAPITriangleMetal`（需 macOS）；`darwin/amd64|arm64` 交叉编译通过

**N1 顶点缓冲已完成**（2026-07-13，D3D12）：
- `CreateBuffer`（UPLOAD）+ `Queue.WriteBuffer`（Map）
- PSO `InputLayout`（`ATTRIBUTE` + `float32x2`）
- `SetVertexBuffer` → `IASetVertexBuffers` → `Draw`
- WGSL `@location(0) pos: vec2f` → HLSL `ATTRIBUTE0`
- `TestVertexBufferTriangle` 30 帧通过

**N2 BindGroup / Uniform 已完成**（2026-07-13，D3D12）：
- WGSL `@group(0) @binding(0) var<uniform>` → HLSL `cbuffer … register(b0)`
- Root signature CBV（root param 0）+ `SetGraphicsRootConstantBufferView`
- 公共 API：`CreateBindGroupLayout` / `CreatePipelineLayout` / `CreateBindGroup` / `SetBindGroup`
- Uniform buffer 256 字节对齐（UPLOAD）
- `TestUniformBindGroupTriangle` 30 帧通过

**N3 Indexed Draw 已完成**（2026-07-13，D3D12）：
- `SetIndexBuffer` → `IASetIndexBuffer`（`uint16` / `uint32`）
- `DrawIndexed` → `DrawIndexedInstanced`
- 公共 API 转发；验收：索引四边形（4 顶点 / 6 索引）
- `TestIndexedTriangle` 30 帧通过

**N4 Compute 已完成**（2026-07-13，D3D12）：
- WGSL `@compute` + `var<storage, read_write>` → HLSL `RWStructuredBuffer` / `cs_5_0`
- Root UAV + `CreateComputePipelineState` + `Dispatch`
- Storage：DEFAULT + `ALLOW_UNORDERED_ACCESS`（COMMON，靠 promotion）；读回：READBACK + `Map`
- 公共 API：`CreateComputePipeline` / `BeginComputePass` / `DispatchWorkgroups` / `CopyBufferToBuffer` / `MapAsync`
- 注意：compute 与 copy 可在**同一** command list（COMMON→COPY_SOURCE；勿用 UAV→COPY_SOURCE）
- `TestComputeWriteReadback` / `TestComputeDispatch` 通过

**N4.1 同列表 compute→copy 已加固**（2026-07-13）：
- 根因：storage 用 COMMON + promotion；Dispatch 后屏障应为 `COMMON→COPY_SOURCE`
- 单次 `Submit` 即可 `Dispatch` + `CopyBufferToBuffer` + `Map` 读回

**N5 Vulkan 顶点缓冲已完成**（2026-07-13）：
- WGSL `@location(0) pos: vec2f` → SPIR-V Input；PSO `VkVertexInput*`（`float32x2`）
- host-visible|coherent `CreateBuffer` + `WriteBuffer`（Map/Unmap）
- `SetVertexBuffer` → `vkCmdBindVertexBuffers`（Present 前 `recordClear`）
- `TestVertexBufferTriangleVulkan` 30 帧通过

**N6 Vulkan BindGroup / Uniform 已完成**（2026-07-13）：
- WGSL `var<uniform>` → SPIR-V Uniform Block（`DescriptorSet`/`Binding`/`Block`）
- `CreateBindGroupLayout` → `VkDescriptorSetLayout`；`CreatePipelineLayout` → `VkPipelineLayout`
- `CreateBindGroup` → pool + `VkDescriptorSet` + `vkUpdateDescriptorSets`
- `SetBindGroup` → `vkCmdBindDescriptorSets`（`recordClear`）
- Device.Destroy 回收 descriptor / swapchain，避免跨测试 device lost
- `TestUniformBindGroupTriangleVulkan` 30 帧通过

**N7 Metal 顶点缓冲已完成**（2026-07-13；交叉编译）：
- WGSL `@location` → MSL `[[attribute(N)]]`
- `newBufferWithLength` + `contents` WriteBuffer；`MTLVertexDescriptor`
- Present 路径 `setVertexBuffer:offset:atIndex:`
- `TestVertexBufferTriangleMetal`（需 macOS 实机）

**N8 Metal BindGroup / Uniform 已完成**（2026-07-13；交叉编译）：
- WGSL `var<uniform>` → MSL `struct _gpu_uniforms` + `constant … [[buffer(0)]]`
- `CreateBindGroup*` + Present 内 `setFragmentBuffer:offset:atIndex:`
- `TestUniformBindGroupTriangleMetal`（需 macOS 实机）

**N9 Vulkan Indexed Draw 已完成**（2026-07-13）：
- `SetIndexBuffer` → `vkCmdBindIndexBuffer`（uint16/uint32）
- `DrawIndexed` → `vkCmdDrawIndexed`
- `TestIndexedTriangleVulkan` 30 帧通过

**N10 Vulkan Compute 已完成**（2026-07-13）：
- WGSL `@compute` + `var<storage, read_write>` → SPIR-V GLCompute（BufferBlock UBO 风格）
- Storage / MapRead buffers；descriptor STORAGE_BUFFER
- `Dispatch` + barrier + `CopyBufferToBuffer`；`Queue.Submit` 真提交
- `TestComputeDispatchVulkan` 读回 `42`

**N11 Metal Compute 已完成**（2026-07-13；交叉编译）：
- WGSL `@compute` → MSL `kernel` + `device uint* [[buffer(0)]]`
- `newComputePipelineStateWithFunction`；`dispatchThreadgroups` + blit `copyFromBuffer`
- `Queue.Submit` commit/wait；`Map` via `contents`
- `TestComputeDispatchMetal`（需 macOS 实机）

**N12 Query / Limits 已完成**（2026-07-13）：
- `NegotiateDeviceLimits`：`RequiredLimits` 校验 ≤ adapter；对齐类 limit 要求 ≥ adapter 最小值
- `Device.Limits()` 返回协商结果（无 required 时用 `DefaultLimits()`）
- HAL `CreateQuerySet` / `Begin|EndOcclusionQuery` / `ResolveQuerySet`
- D3D12：`CreateQueryHeap` + Begin/End/Resolve；BeginRenderPass 设置 viewport/scissor
- `TestLimitsNegotiation*`；`TestOcclusionQueryResolve`（读回 samples≠0）
- Vulkan / Metal / WASM：Query 返回 not implemented

**J2 WASM 三角形 已完成**（2026-07-13；交叉编译）：
- 浏览器原生 WGSL → `createRenderPipeline`（`layout: auto`）
- `setPipeline` / `draw`；`DrawTriangleAndPresent` 辅助
- `TestJ2DrawTriangle30Frames`；`TestPublicAPITriangleWASM`（需浏览器 WebGPU）
- `examples/triangle` 在 `GOOS=js` 下可交叉编译

**N13 ErrorScope 已完成**（2026-07-14）：
- `PushErrorScope` / `PopErrorScope` 栈；filter = validation / out-of-memory / internal
- 仅捕获首个匹配错误；嵌套 filter 向上冒泡
- `SetUncapturedErrorCallback`；空栈 Pop → `ErrOperationError`
- Create* 校验失败经 `validationError` / `wrapErr` 注入 scope
- `TestErrorScope*`

**N14 Timestamp Query 已完成**（2026-07-14）：
- D3D12：`QUERY_HEAP_TYPE_TIMESTAMP` + `EndQuery` 实现 `WriteTimestamp`
- `ResolveQuerySet` 按 query type（occlusion/timestamp）分流
- `Queue.GetTimestampPeriod()` ← `ID3D12CommandQueue::GetTimestampFrequency`
- Adapter 广告 `timestamp-query`；`RequiredFeatures` 可启用
- `TestTimestampQueryResolve`（compute 前后双 stamp，t1≥t0，period>0）

**J3 WASM BindGroup / Uniform 已完成**（2026-07-14；交叉编译）：
- `createBindGroupLayout` / `createPipelineLayout` / `createBindGroup`
- `setBindGroup` / `setVertexBuffer`；`CreateRenderPipeline` 支持显式 layout
- `TestJ3UniformBindGroupTriangle`；`TestUniformBindGroupTriangleWASM`（需浏览器）

**N15 Depth（depth32float）已完成**（2026-07-14）：
- HAL：`BeginRenderPass` 可选 depth view；`RenderPipelineDescriptor` Depth* 字段
- D3D12：`CreateTexture(depth32float)` + DSV；PSO `DepthStencilState`；`ClearDepthStencilView`（SyscallN）
- 公共 API：`DepthStencil` / `DepthStencilAttachment` 转发
- `TestDepthRejectFarTriangle`（近写远拒，occlusion=0）；Vulkan/Metal/WASM 签名占位、暂不实现

**N16 Stencil（depth24plus-stencil8）已完成**（2026-07-14）：
- HAL：stencil clear 参数；`SetStencilReference`；PSO Stencil* 字段
- D3D12：`D24_UNORM_S8_UINT` 纹理；PSO stencil ops；`OMSetStencilRef`；清 stencil
- 公共 API：`StencilFront/Back` / `SetStencilReference` / stencil clear 转发
- `TestStencilRejectWrongRef`（写 ref=1，测 ref=0 equal 拒，occlusion=0）

**N17 Multisample（MSAA4 + Resolve）已完成**（2026-07-14）：
- HAL：`SampleCount`；`BeginRenderPass` resolveView；PSO SampleCount/Mask
- D3D12：离屏 MSAA 彩色纹理 + RTV；`ResolveSubresource`；swapchain 作 ResolveTarget
- 公共 API：`Multisample.Count=4` + `ResolveTarget` 转发
- `TestMultisampleResolveTriangle`（MSAA4→swapchain resolve ×10）

**N18 Vulkan Occlusion Query 已完成**（2026-07-14）：
- `vkCreateQueryPool` / `vkCmdBegin|EndQuery` / `vkCmdCopyQueryPoolResults`
- 查询录制并入 surface `recordClear`（EndRenderPass 后 resolve）；`QueryResolve` → `TRANSFER_DST`
- `TestOcclusionQueryResolveVulkan`（samples≠0）

**N19 Vulkan Timestamp Query 已完成**（2026-07-14）：
- `VK_QUERY_TYPE_TIMESTAMP` + `vkCmdWriteTimestamp`；Adapter 广告 `timestamp-query`
- `GetTimestampPeriod` ← `VkPhysicalDeviceLimits.timestampPeriod`
- compute CB 录制：Reset → stamp0 → dispatch → stamp1 → ResolveQuerySet
- `TestTimestampQueryResolveVulkan`（t1≥t0，period>0）

**J4 WASM Compute 已完成**（2026-07-14）：
- `createComputePipeline` / `beginComputePass` / `dispatchWorkgroups`
- `copyBufferToBuffer` + `mapAsync`/`getMappedRange` 读回
- HAL `CreateComputePipeline` 增加 optional `layout`（浏览器显式 PipelineLayout）
- `TestComputeDispatchWASM` / `TestJ4ComputeDispatch`（交叉编译；浏览器待跑，读回 42）

**N21 Metal Occlusion Query 已完成**（2026-07-14）：
- `visibilityResultBuffer` + `setVisibilityResultMode:Counting`
- Resolve：blit query buffer → dest；Present deferred 路径录制
- `TestOcclusionQueryResolveMetal`（交叉编译；实机待跑，samples≠0）

**N22 Metal Timestamp Query 已完成**（2026-07-14）：
- `MTLCounterSampleBuffer`（timestamp counter set）；Adapter 广告 `timestamp-query`
- compute 编码 `sampleCountersInBuffer`；blit `resolveCounters` → dest
- `GetTimestampPeriod` = 1.0（Apple GPU 解析结果为 ns）
- `TestTimestampQueryResolveMetal`（交叉编译；实机待跑，t1≥t0，period>0）

**下一次默认**：Linux arm64 trampoline，或各平台实机/浏览器验收。

---

## 失败复盘（避免重蹈）

1. 一次铺四平台 + 全 API stub，表面能编，真实路径半成品。  
2. D3D12 COM 未先做最小探针就叠 Queue/Swapchain。  
3. 缺少「每步可失败可回滚」的测试闸门。  

之后：**改动面 ≤ 一个子任务文件集；先红测/探针，再接业务。**
