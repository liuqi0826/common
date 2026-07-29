//go:build windows

package d3d12

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

// 虚表索引从 IUnknown::QueryInterface 起按 0 基址编号。
// 各继承链旁注明对应方法（Windows SDK 10.0.26100）。

// IDXGIFactory2 虚表：IUnknown(0-2) + IDXGIObject(3-6) + IDXGIFactory(7-11) + IDXGIFactory1(12-13) + Factory2…
const (
	idxFactoryMakeWindowAssociation = 8  // MakeWindowAssociation
	idxFactoryEnumAdapters1         = 12 // EnumAdapters1
	idxFactoryCreateSwapChainHwnd   = 15 // CreateSwapChainForHwnd
)

// IDXGIAdapter1 虚表：IUnknown(0-2) + IDXGIObject(3-6) + IDXGIAdapter(7-9) + Adapter1(10)
const idxAdapterGetDesc1 = 10 // GetDesc1

// ID3D12Device 虚表：IUnknown(0-2) + ID3D12Object(3-6)；Device 方法从 7 起
const (
	idxDeviceGetNodeCount                     = 7
	idxDeviceCreateCommandQueue               = 8
	idxDeviceCreateCommandAllocator           = 9
	idxDeviceCreateGraphicsPipelineState      = 10
	idxDeviceCreateComputePipelineState       = 11
	idxDeviceCreateCommandList                = 12
	idxDeviceCheckFeatureSupport              = 13
	idxDeviceCreateDescriptorHeap             = 14
	idxDeviceGetDescriptorHandleIncrementSize = 15
	idxDeviceCreateRootSignature              = 16
	idxDeviceCreateConstantBufferView         = 17
	idxDeviceCreateShaderResourceView         = 18
	idxDeviceCreateUnorderedAccessView        = 19
	idxDeviceCreateRenderTargetView           = 20
	idxDeviceCreateDepthStencilView           = 21
	idxDeviceCreateSampler                    = 22
	idxDeviceCreateCommittedResource          = 27
	idxDeviceCreateFence                      = 36
	idxDeviceCreateQueryHeap                  = 39
)

// ID3D12CommandQueue：IUnknown(0-2) + ID3D12Object(3-6) + ID3D12DeviceChild(7) + ID3D12Pageable（空）+ Queue...
// DeviceChild::GetDevice(7) 之后：GetDesc(8)、ExecuteCommandLists(10)、… Signal(14)
const (
	idxQueueExecuteCommandLists   = 10
	idxQueueSignal                = 14
	idxQueueGetTimestampFrequency = 16
)

// ID3D12GraphicsCommandList：IUnknown(0-2)+Object(3-6)+DeviceChild(7)+CommandList::GetType(8)，其后为 list 方法
const (
	idxListClose                             = 9
	idxListReset                             = 10
	idxListDrawInstanced                     = 12
	idxListDrawIndexedInstanced              = 13
	idxListDispatch                          = 14
	idxListCopyBufferRegion                  = 15
	idxListCopyTextureRegion                 = 16
	idxListCopyTiles                         = 18
	idxListResolveSubresource                = 19
	idxListIASetPrimitiveTopology            = 20
	idxListRSSetViewports                    = 21
	idxListRSSetScissorRects                 = 22
	idxListOMSetBlendFactor                  = 23
	idxListOMSetStencilRef                   = 24
	idxListSetPipelineState                  = 25
	idxListResourceBarrier                   = 26
	idxListExecuteBundle                     = 27
	idxListSetDescriptorHeaps                = 28
	idxListSetComputeRootSignature           = 29
	idxListSetGraphicsRootSignature          = 30
	idxListSetComputeRootDescriptorTable     = 31
	idxListSetGraphicsRootDescriptorTable    = 32
	idxListSetGraphicsRootConstantBufferView = 38
	idxListSetComputeRootUnorderedAccessView = 41
	idxListIASetIndexBuffer                  = 43
	idxListIASetVertexBuffers                = 44
	idxListOMSetRenderTargets                = 46
	idxListClearDepthStencilView             = 47
	idxListClearRenderTargetView             = 48
	idxListBeginQuery                        = 52
	idxListEndQuery                          = 53
	idxListResolveQueryData                  = 54
)

// ID3D12CommandAllocator 虚表：IUnknown(0-2)+Object(3-6)+DeviceChild(7)+Reset(8)
const idxAllocatorReset = 8

// ID3D12DescriptorHeap 虚表：IUnknown(0-2)+Object(3-6)+DeviceChild(7)+GetDesc(8)+GetCPUDescriptorHandleForHeapStart(9)+GetGPUDescriptorHandleForHeapStart(10)
const (
	idxHeapGetCPUDescriptorHandleForHeapStart = 9
	idxHeapGetGPUDescriptorHandleForHeapStart = 10
)
// ID3D12Fence 虚表：IUnknown(0-2)+Object(3-6)+DeviceChild(7)+GetCompletedValue(8)+SetEventOnCompletion(9)
const (
	idxFenceGetCompletedValue    = 8
	idxFenceSetEventOnCompletion = 9
)

// ID3D12Resource 虚表：IUnknown(0-2)+Object(3-6)+DeviceChild(7)+Map(8)+Unmap(9)+GetDesc(10)+GetGPUVirtualAddress(11)
const (
	idxResourceMap                  = 8
	idxResourceUnmap                = 9
	idxResourceGetGPUVirtualAddress = 11
)

// IDXGISwapChain3 虚表：SwapChain 的 Present(8)/GetBuffer(9)/ResizeBuffers(13)；SwapChain3 的 GetCurrentBackBufferIndex(36)
const (
	idxSwapPresent                   = 8
	idxSwapGetBuffer                 = 9
	idxSwapResizeBuffers             = 13
	idxSwapGetCurrentBackBufferIndex = 36
)

func factoryEnumAdapters1(factory unsafe.Pointer, index uint32) (unsafe.Pointer, error) {
	var adapter unsafe.Pointer
	fn := slot(factory, idxFactoryEnumAdapters1)
	r, _ := call(fn, uintptr(factory), uintptr(index), uintptr(unsafe.Pointer(&adapter)))
	if err := hresult(r); err != nil {
		return nil, err
	}
	return adapter, nil
}

func adapterGetDesc1(adapter unsafe.Pointer, desc *dxgiAdapterDesc1) error {
	fn := slot(adapter, idxAdapterGetDesc1)
	r, _ := call(fn, uintptr(adapter), uintptr(unsafe.Pointer(desc)))
	return hresult(r)
}

func factoryMakeWindowAssociation(factory unsafe.Pointer, hwnd uintptr, flags uint32) error {
	fn := slot(factory, idxFactoryMakeWindowAssociation)
	r, _ := call(fn, uintptr(factory), hwnd, uintptr(flags))
	return hresult(r)
}

func factoryCreateSwapChainForHwnd(factory, commandQueue unsafe.Pointer, hwnd uintptr, desc *dxgiSwapChainDesc1) (unsafe.Pointer, error) {
	var swap unsafe.Pointer
	fn := slot(factory, idxFactoryCreateSwapChainHwnd)
	// D3D12：pDevice 必须是直接命令队列（IUnknown），不能是 ID3D12Device。
	r, _ := call(fn,
		uintptr(factory),
		uintptr(commandQueue),
		hwnd,
		uintptr(unsafe.Pointer(desc)),
		0, // 全屏描述 pFullscreenDesc
		0, // 限制输出 pRestrictToOutput
		uintptr(unsafe.Pointer(&swap)),
	)
	if err := hresult(r); err != nil {
		return nil, err
	}
	return swap, nil
}

func deviceCreateCommandQueue(dev unsafe.Pointer, desc *d3d12CommandQueueDesc) (unsafe.Pointer, error) {
	var queue unsafe.Pointer
	fn := slot(dev, idxDeviceCreateCommandQueue)
	r, _ := call(fn, uintptr(dev), uintptr(unsafe.Pointer(desc)), uintptr(unsafe.Pointer(&iidID3D12CommandQueue)), uintptr(unsafe.Pointer(&queue)))
	if err := hresult(r); err != nil {
		return nil, err
	}
	return queue, nil
}

func deviceCreateCommandAllocator(dev unsafe.Pointer, listType int32) (unsafe.Pointer, error) {
	var alloc unsafe.Pointer
	fn := slot(dev, idxDeviceCreateCommandAllocator)
	r, _ := call(fn, uintptr(dev), uintptr(listType), uintptr(unsafe.Pointer(&iidID3D12CommandAllocator)), uintptr(unsafe.Pointer(&alloc)))
	if err := hresult(r); err != nil {
		return nil, err
	}
	return alloc, nil
}

func deviceCreateCommandList(dev unsafe.Pointer, nodeMask uint32, listType int32, alloc, initialPSO unsafe.Pointer) (unsafe.Pointer, error) {
	var list unsafe.Pointer
	fn := slot(dev, idxDeviceCreateCommandList)
	r, _ := call(fn, uintptr(dev), uintptr(nodeMask), uintptr(listType), uintptr(alloc), uintptr(initialPSO),
		uintptr(unsafe.Pointer(&iidID3D12GraphicsCommandList)), uintptr(unsafe.Pointer(&list)))
	if err := hresult(r); err != nil {
		return nil, err
	}
	return list, nil
}

func deviceCreateDescriptorHeap(dev unsafe.Pointer, desc *d3d12DescriptorHeapDesc) (unsafe.Pointer, error) {
	var heap unsafe.Pointer
	fn := slot(dev, idxDeviceCreateDescriptorHeap)
	r, _ := call(fn, uintptr(dev), uintptr(unsafe.Pointer(desc)), uintptr(unsafe.Pointer(&iidID3D12DescriptorHeap)), uintptr(unsafe.Pointer(&heap)))
	if err := hresult(r); err != nil {
		return nil, err
	}
	return heap, nil
}

func deviceGetDescriptorHandleIncrementSize(dev unsafe.Pointer, heapType int32) uint32 {
	fn := slot(dev, idxDeviceGetDescriptorHandleIncrementSize)
	r, _ := call(fn, uintptr(dev), uintptr(heapType))
	return uint32(r)
}

func deviceCreateRenderTargetView(dev, resource unsafe.Pointer, dest d3d12CPUDescriptorHandle) {
	fn := slot(dev, idxDeviceCreateRenderTargetView)
	_, _ = call(fn, uintptr(dev), uintptr(resource), 0, dest.Ptr)
}

func deviceCreateDepthStencilView(dev, resource unsafe.Pointer, dest d3d12CPUDescriptorHandle) {
	fn := slot(dev, idxDeviceCreateDepthStencilView)
	_, _ = call(fn, uintptr(dev), uintptr(resource), 0, dest.Ptr)
}

func deviceCreateShaderResourceView(dev, resource unsafe.Pointer, dest d3d12CPUDescriptorHandle) {
	fn := slot(dev, idxDeviceCreateShaderResourceView)
	// pDesc=nil：根据资源创建默认 SRV
	_, _ = call(fn, uintptr(dev), uintptr(resource), 0, dest.Ptr)
}

func deviceCreateSampler(dev unsafe.Pointer, desc *d3d12SamplerDesc, dest d3d12CPUDescriptorHandle) {
	fn := slot(dev, idxDeviceCreateSampler)
	_, _ = call(fn, uintptr(dev), uintptr(unsafe.Pointer(desc)), dest.Ptr)
	runtime.KeepAlive(desc)
}

func deviceCreateFence(dev unsafe.Pointer, initial uint64, flags uint32) (unsafe.Pointer, error) {
	var fence unsafe.Pointer
	fn := slot(dev, idxDeviceCreateFence)
	r, _ := call(fn, uintptr(dev), uintptr(initial), uintptr(flags), uintptr(unsafe.Pointer(&iidID3D12Fence)), uintptr(unsafe.Pointer(&fence)))
	if err := hresult(r); err != nil {
		return nil, err
	}
	return fence, nil
}

func deviceCreateQueryHeap(dev unsafe.Pointer, desc *d3d12QueryHeapDesc) (unsafe.Pointer, error) {
	var heap unsafe.Pointer
	fn := slot(dev, idxDeviceCreateQueryHeap)
	r, _ := call(fn,
		uintptr(dev),
		uintptr(unsafe.Pointer(desc)),
		uintptr(unsafe.Pointer(&iidID3D12QueryHeap)),
		uintptr(unsafe.Pointer(&heap)),
	)
	runtime.KeepAlive(desc)
	if err := hresult(r); err != nil {
		return nil, err
	}
	return heap, nil
}

func listBeginQuery(list, queryHeap unsafe.Pointer, queryType, index uint32) {
	fn := slot(list, idxListBeginQuery)
	_, _ = call(fn, uintptr(list), uintptr(queryHeap), uintptr(queryType), uintptr(index))
}

func listEndQuery(list, queryHeap unsafe.Pointer, queryType, index uint32) {
	fn := slot(list, idxListEndQuery)
	_, _ = call(fn, uintptr(list), uintptr(queryHeap), uintptr(queryType), uintptr(index))
}

func listResolveQueryData(list, queryHeap unsafe.Pointer, queryType, startIndex, numQueries uint32, dest unsafe.Pointer, destOffset uint64) {
	fn := slot(list, idxListResolveQueryData)
	_, _ = call(fn,
		uintptr(list),
		uintptr(queryHeap),
		uintptr(queryType),
		uintptr(startIndex),
		uintptr(numQueries),
		uintptr(dest),
		uintptr(destOffset),
	)
}

func queueExecuteCommandLists(queue unsafe.Pointer, lists []unsafe.Pointer) {
	fn := slot(queue, idxQueueExecuteCommandLists)
	var ptr uintptr
	if len(lists) > 0 {
		ptr = uintptr(unsafe.Pointer(&lists[0]))
	}
	_, _ = call(fn, uintptr(queue), uintptr(len(lists)), ptr)
}

func queueSignal(queue, fence unsafe.Pointer, value uint64) error {
	fn := slot(queue, idxQueueSignal)
	r, _ := call(fn, uintptr(queue), uintptr(fence), uintptr(value))
	return hresult(r)
}

func queueGetTimestampFrequency(queue unsafe.Pointer) (uint64, error) {
	var freq uint64
	fn := slot(queue, idxQueueGetTimestampFrequency)
	r, _ := call(fn, uintptr(queue), uintptr(unsafe.Pointer(&freq)))
	if err := hresult(r); err != nil {
		return 0, err
	}
	return freq, nil
}

func listClose(list unsafe.Pointer) error {
	fn := slot(list, idxListClose)
	r, _ := call(fn, uintptr(list))
	return hresult(r)
}

func listReset(list, alloc, pso unsafe.Pointer) error {
	fn := slot(list, idxListReset)
	r, _ := call(fn, uintptr(list), uintptr(alloc), uintptr(pso))
	return hresult(r)
}

func listResourceBarrier(list unsafe.Pointer, barriers []d3d12ResourceBarrier) {
	if len(barriers) == 0 {
		return
	}
	fn := slot(list, idxListResourceBarrier)
	_, _ = call(fn, uintptr(list), uintptr(len(barriers)), uintptr(unsafe.Pointer(&barriers[0])))
	runtime.KeepAlive(barriers)
}

func listOMSetRenderTargets(list unsafe.Pointer, handle d3d12CPUDescriptorHandle) {
	fn := slot(list, idxListOMSetRenderTargets)
	// RTsSingleHandleToDescriptorRange = TRUE，表示单个连续句柄。
	_, _ = call(fn, uintptr(list), 1, uintptr(unsafe.Pointer(&handle)), 1, 0)
	runtime.KeepAlive(handle)
}

func listOMSetRenderTargetsDSV(list unsafe.Pointer, rtv, dsv d3d12CPUDescriptorHandle) {
	fn := slot(list, idxListOMSetRenderTargets)
	_, _ = call(fn, uintptr(list), 1, uintptr(unsafe.Pointer(&rtv)), 1, uintptr(unsafe.Pointer(&dsv)))
	runtime.KeepAlive(rtv)
	runtime.KeepAlive(dsv)
}

func listRSSetViewports(list unsafe.Pointer, viewports []d3d12Viewport) {
	if len(viewports) == 0 {
		return
	}
	fn := slot(list, idxListRSSetViewports)
	_, _ = call(fn, uintptr(list), uintptr(len(viewports)), uintptr(unsafe.Pointer(&viewports[0])))
	runtime.KeepAlive(viewports)
}

func listRSSetScissorRects(list unsafe.Pointer, rects []d3d12Rect) {
	if len(rects) == 0 {
		return
	}
	fn := slot(list, idxListRSSetScissorRects)
	_, _ = call(fn, uintptr(list), uintptr(len(rects)), uintptr(unsafe.Pointer(&rects[0])))
	runtime.KeepAlive(rects)
}

func listResolveSubresource(list, dstResource unsafe.Pointer, dstSubresource uint32, srcResource unsafe.Pointer, srcSubresource, format uint32) {
	fn := slot(list, idxListResolveSubresource)
	_, _ = call(fn,
		uintptr(list),
		uintptr(dstResource),
		uintptr(dstSubresource),
		uintptr(srcResource),
		uintptr(srcSubresource),
		uintptr(format),
	)
}

func listOMSetStencilRef(list unsafe.Pointer, ref uint32) {
	fn := slot(list, idxListOMSetStencilRef)
	_, _ = call(fn, uintptr(list), uintptr(ref))
}

func listClearRenderTargetView(list unsafe.Pointer, handle d3d12CPUDescriptorHandle, color [4]float32) {
	fn := slot(list, idxListClearRenderTargetView)
	// RenderTargetView 按值传递（8 字节结构体 → 寄存器）。
	_, _ = call(fn, uintptr(list), handle.Ptr, uintptr(unsafe.Pointer(&color[0])), 0, 0)
	runtime.KeepAlive(color)
}

func listSetPipelineState(list, pso unsafe.Pointer) {
	fn := slot(list, idxListSetPipelineState)
	_, _ = call(fn, uintptr(list), uintptr(pso))
}

func listSetGraphicsRootSignature(list, rootSig unsafe.Pointer) {
	fn := slot(list, idxListSetGraphicsRootSignature)
	_, _ = call(fn, uintptr(list), uintptr(rootSig))
}

func listSetGraphicsRootConstantBufferView(list unsafe.Pointer, rootParameterIndex uint32, bufferLocation uint64) {
	fn := slot(list, idxListSetGraphicsRootConstantBufferView)
	_, _ = call(fn, uintptr(list), uintptr(rootParameterIndex), uintptr(bufferLocation))
}

func listSetDescriptorHeaps(list unsafe.Pointer, heaps []unsafe.Pointer) {
	if len(heaps) == 0 {
		return
	}
	fn := slot(list, idxListSetDescriptorHeaps)
	_, _ = call(fn, uintptr(list), uintptr(len(heaps)), uintptr(unsafe.Pointer(&heaps[0])))
	runtime.KeepAlive(heaps)
}

func listSetGraphicsRootDescriptorTable(list unsafe.Pointer, rootParameterIndex uint32, baseDescriptor d3d12GPUDescriptorHandle) {
	fn := slot(list, idxListSetGraphicsRootDescriptorTable)
	_, _ = call(fn, uintptr(list), uintptr(rootParameterIndex), uintptr(baseDescriptor.Ptr))
}

func listCopyTextureRegion(list unsafe.Pointer, dst *d3d12TextureCopyLocation, dstX, dstY, dstZ uint32, src *d3d12TextureCopyLocation, srcBox *d3d12Box) {
	fn := slot(list, idxListCopyTextureRegion)
	var boxPtr uintptr
	if srcBox != nil {
		boxPtr = uintptr(unsafe.Pointer(srcBox))
	}
	_, _ = call(fn,
		uintptr(list),
		uintptr(unsafe.Pointer(dst)),
		uintptr(dstX), uintptr(dstY), uintptr(dstZ),
		uintptr(unsafe.Pointer(src)),
		boxPtr,
	)
	runtime.KeepAlive(dst)
	runtime.KeepAlive(src)
	runtime.KeepAlive(srcBox)
}

func listIASetPrimitiveTopology(list unsafe.Pointer, topology uint32) {
	fn := slot(list, idxListIASetPrimitiveTopology)
	_, _ = call(fn, uintptr(list), uintptr(topology))
}

func listDrawInstanced(list unsafe.Pointer, vertexCount, instanceCount, startVertex, startInstance uint32) {
	fn := slot(list, idxListDrawInstanced)
	_, _ = call(fn, uintptr(list), uintptr(vertexCount), uintptr(instanceCount), uintptr(startVertex), uintptr(startInstance))
}

func listDrawIndexedInstanced(list unsafe.Pointer, indexCount, instanceCount, startIndex uint32, baseVertex int32, startInstance uint32) {
	fn := slot(list, idxListDrawIndexedInstanced)
	_, _ = call(fn, uintptr(list), uintptr(indexCount), uintptr(instanceCount), uintptr(startIndex), uintptr(int32(baseVertex)), uintptr(startInstance))
}

func listDispatch(list unsafe.Pointer, x, y, z uint32) {
	fn := slot(list, idxListDispatch)
	_, _ = call(fn, uintptr(list), uintptr(x), uintptr(y), uintptr(z))
}

func listCopyBufferRegion(list unsafe.Pointer, dst unsafe.Pointer, dstOffset uint64, src unsafe.Pointer, srcOffset, size uint64) {
	fn := slot(list, idxListCopyBufferRegion)
	_, _ = call(fn, uintptr(list), uintptr(dst), uintptr(dstOffset), uintptr(src), uintptr(srcOffset), uintptr(size))
}

func listSetComputeRootSignature(list, rootSig unsafe.Pointer) {
	fn := slot(list, idxListSetComputeRootSignature)
	_, _ = call(fn, uintptr(list), uintptr(rootSig))
}

func listSetComputeRootUnorderedAccessView(list unsafe.Pointer, rootParameterIndex uint32, bufferLocation uint64) {
	fn := slot(list, idxListSetComputeRootUnorderedAccessView)
	_, _ = call(fn, uintptr(list), uintptr(rootParameterIndex), uintptr(bufferLocation))
}

func listIASetIndexBuffer(list unsafe.Pointer, view *d3d12IndexBufferView) {
	fn := slot(list, idxListIASetIndexBuffer)
	if view == nil {
		_, _ = call(fn, uintptr(list), 0)
		return
	}
	_, _ = call(fn, uintptr(list), uintptr(unsafe.Pointer(view)))
	runtime.KeepAlive(view)
}

func listIASetVertexBuffers(list unsafe.Pointer, startSlot uint32, views []d3d12VertexBufferView) {
	if len(views) == 0 {
		fn := slot(list, idxListIASetVertexBuffers)
		_, _ = call(fn, uintptr(list), uintptr(startSlot), 0, 0)
		return
	}
	fn := slot(list, idxListIASetVertexBuffers)
	_, _ = call(fn, uintptr(list), uintptr(startSlot), uintptr(len(views)), uintptr(unsafe.Pointer(&views[0])))
	runtime.KeepAlive(views)
}

func resourceMap(res unsafe.Pointer, subresource uint32, readRange *d3d12Range, outData *unsafe.Pointer) error {
	// 必须在 SyscallN 实参列表里做 Pointer→uintptr 转换；经 call(...uintptr) 提前转换
	// 时，栈增长会使 Map 写到旧地址，调用方看到的 *outData 仍为 nil。
	fn := slot(res, idxResourceMap)
	if fn == 0 {
		return fmt.Errorf("d3d12: nil Map")
	}
	r, _, _ := syscall.SyscallN(fn,
		uintptr(res),
		uintptr(subresource),
		uintptr(unsafe.Pointer(readRange)),
		uintptr(unsafe.Pointer(outData)),
	)
	runtime.KeepAlive(res)
	runtime.KeepAlive(readRange)
	runtime.KeepAlive(outData)
	return hresult(r)
}

func resourceUnmap(res unsafe.Pointer, subresource uint32, writtenRange *d3d12Range) {
	fn := slot(res, idxResourceUnmap)
	if fn == 0 {
		return
	}
	_, _, _ = syscall.SyscallN(fn,
		uintptr(res),
		uintptr(subresource),
		uintptr(unsafe.Pointer(writtenRange)),
	)
	runtime.KeepAlive(res)
	runtime.KeepAlive(writtenRange)
}

func resourceGetGPUVirtualAddress(res unsafe.Pointer) uint64 {
	fn := slot(res, idxResourceGetGPUVirtualAddress)
	r, _ := call(fn, uintptr(res))
	return uint64(r)
}

func allocatorReset(alloc unsafe.Pointer) error {
	fn := slot(alloc, idxAllocatorReset)
	r, _ := call(fn, uintptr(alloc))
	return hresult(r)
}

func heapGetCPUDescriptorHandleForHeapStart(heap unsafe.Pointer) d3d12CPUDescriptorHandle {
	// 在 Win32 上，C 虚表使用隐藏的 RetVal 出参（而非经 RAX 返回）。
	var handle d3d12CPUDescriptorHandle
	fn := slot(heap, idxHeapGetCPUDescriptorHandleForHeapStart)
	_, _ = call(fn, uintptr(heap), uintptr(unsafe.Pointer(&handle)))
	return handle
}

func heapGetGPUDescriptorHandleForHeapStart(heap unsafe.Pointer) d3d12GPUDescriptorHandle {
	var handle d3d12GPUDescriptorHandle
	fn := slot(heap, idxHeapGetGPUDescriptorHandleForHeapStart)
	_, _ = call(fn, uintptr(heap), uintptr(unsafe.Pointer(&handle)))
	return handle
}

func fenceGetCompletedValue(fence unsafe.Pointer) uint64 {
	fn := slot(fence, idxFenceGetCompletedValue)
	r, _ := call(fn, uintptr(fence))
	return uint64(r)
}

func fenceSetEventOnCompletion(fence unsafe.Pointer, value uint64, event uintptr) error {
	fn := slot(fence, idxFenceSetEventOnCompletion)
	r, _ := call(fn, uintptr(fence), uintptr(value), event)
	return hresult(r)
}

func swapPresent(swap unsafe.Pointer, syncInterval, flags uint32) error {
	fn := slot(swap, idxSwapPresent)
	r, _ := call(fn, uintptr(swap), uintptr(syncInterval), uintptr(flags))
	return hresult(r)
}

func swapGetBuffer(swap unsafe.Pointer, index uint32) (unsafe.Pointer, error) {
	var res unsafe.Pointer
	fn := slot(swap, idxSwapGetBuffer)
	r, _ := call(fn, uintptr(swap), uintptr(index), uintptr(unsafe.Pointer(&iidID3D12Resource)), uintptr(unsafe.Pointer(&res)))
	if err := hresult(r); err != nil {
		return nil, err
	}
	return res, nil
}

func swapResizeBuffers(swap unsafe.Pointer, count, width, height, format, flags uint32) error {
	fn := slot(swap, idxSwapResizeBuffers)
	r, _ := call(fn, uintptr(swap), uintptr(count), uintptr(width), uintptr(height), uintptr(format), uintptr(flags))
	return hresult(r)
}

func swapGetCurrentBackBufferIndex(swap unsafe.Pointer) uint32 {
	fn := slot(swap, idxSwapGetCurrentBackBufferIndex)
	r, _ := call(fn, uintptr(swap))
	return uint32(r)
}

func queryInterface(obj unsafe.Pointer, iid *guid) (unsafe.Pointer, error) {
	var out unsafe.Pointer
	u := (*iunknown)(obj)
	r, _ := call(u.vtbl.QueryInterface, uintptr(obj), uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	if err := hresult(r); err != nil {
		return nil, err
	}
	return out, nil
}

func fmtErr(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("d3d12: %s: %w", op, err)
}
