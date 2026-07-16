//go:build (linux && !android) || windows

package vulkan

import (
	"fmt"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
)

// Device 包装 VkDevice 与图形队列。
type Device struct {
	inst            *Instance
	physical        uintptr
	device          uintptr // VkDevice
	queueObj        uintptr // VkQueue
	gfxFamily       uint32
	label           string
	queue           *Queue
	timestampPeriod float64

	getDeviceProcAddr           uintptr
	createSwapchainKHR          uintptr
	destroySwapchainKHR         uintptr
	getSwapchainImagesKHR       uintptr
	acquireNextImageKHR         uintptr
	queuePresentKHR             uintptr
	createImageView             uintptr
	destroyImageView            uintptr
	createRenderPass            uintptr
	destroyRenderPass           uintptr
	createFramebuffer           uintptr
	destroyFramebuffer          uintptr
	createCommandPool           uintptr
	destroyCommandPool          uintptr
	allocateCommandBuffers      uintptr
	beginCommandBuffer          uintptr
	endCommandBuffer            uintptr
	cmdBeginRenderPass          uintptr
	cmdEndRenderPass            uintptr
	queueSubmit                 uintptr
	deviceWaitIdle              uintptr
	createSemaphore             uintptr
	destroySemaphore            uintptr
	createFence                 uintptr
	destroyFence                uintptr
	waitForFences               uintptr
	resetFences                 uintptr
	freeCommandBuffers          uintptr
	createShaderModule          uintptr
	destroyShaderModule         uintptr
	createPipelineLayout        uintptr
	destroyPipelineLayout       uintptr
	createGraphicsPipelines     uintptr
	destroyPipeline             uintptr
	cmdBindPipeline             uintptr
	cmdSetViewport              uintptr
	cmdSetScissor               uintptr
	cmdDraw                     uintptr
	cmdBindVertexBuffers        uintptr
	cmdBindIndexBuffer          uintptr
	cmdDrawIndexed              uintptr
	createBuffer                uintptr
	destroyBuffer               uintptr
	getBufferMemoryRequirements uintptr
	allocateMemory              uintptr
	freeMemory                  uintptr
	bindBufferMemory            uintptr
	mapMemory                   uintptr
	unmapMemory                 uintptr
	createDescriptorSetLayout   uintptr
	destroyDescriptorSetLayout  uintptr
	createDescriptorPool        uintptr
	destroyDescriptorPool       uintptr
	allocateDescriptorSets      uintptr
	updateDescriptorSets        uintptr
	cmdBindDescriptorSets       uintptr
	createComputePipelines      uintptr
	cmdDispatch                 uintptr
	cmdPipelineBarrier          uintptr
	cmdCopyBuffer               uintptr
	createQueryPool             uintptr
	destroyQueryPool            uintptr
	cmdResetQueryPool           uintptr
	cmdBeginQuery               uintptr
	cmdEndQuery                 uintptr
	cmdCopyQueryPoolResults     uintptr
	cmdWriteTimestamp           uintptr

	// 由 Device.Destroy 销毁的已持有描述符资源。
	descPools      []uintptr
	descSetLayouts []uintptr
	pipeLayouts    []uintptr
	surfaces       []*Surface
	computePool    uintptr
}

func (this *Device) deviceProc(name string) (uintptr, error) {
	n, buf := cstr(name)
	var r uintptr
	if this.getDeviceProcAddr != 0 {
		r, _ = vkCall(this.getDeviceProcAddr, this.device, ptr(unsafe.Pointer(n)))
	}
	if r == 0 {
		r, _ = vkCall(this.inst.getProc, this.inst.handle, ptr(unsafe.Pointer(n)))
	}
	keep(buf)
	if r == 0 {
		return 0, fmt.Errorf("vulkan: missing device proc %s", name)
	}
	return r, nil
}

func (this *Device) resolveDeviceFns() error {
	gdp, err := this.inst.instanceProc("vkGetDeviceProcAddr")
	if err != nil {
		return err
	}
	this.getDeviceProcAddr = gdp
	must := func(name string, dst *uintptr) error {
		*dst, err = this.deviceProc(name)
		return err
	}
	for _, x := range []struct {
		n string
		p *uintptr
	}{
		{"vkCreateSwapchainKHR", &this.createSwapchainKHR},
		{"vkDestroySwapchainKHR", &this.destroySwapchainKHR},
		{"vkGetSwapchainImagesKHR", &this.getSwapchainImagesKHR},
		{"vkAcquireNextImageKHR", &this.acquireNextImageKHR},
		{"vkQueuePresentKHR", &this.queuePresentKHR},
		{"vkCreateImageView", &this.createImageView},
		{"vkDestroyImageView", &this.destroyImageView},
		{"vkCreateRenderPass", &this.createRenderPass},
		{"vkDestroyRenderPass", &this.destroyRenderPass},
		{"vkCreateFramebuffer", &this.createFramebuffer},
		{"vkDestroyFramebuffer", &this.destroyFramebuffer},
		{"vkCreateCommandPool", &this.createCommandPool},
		{"vkDestroyCommandPool", &this.destroyCommandPool},
		{"vkAllocateCommandBuffers", &this.allocateCommandBuffers},
		{"vkBeginCommandBuffer", &this.beginCommandBuffer},
		{"vkEndCommandBuffer", &this.endCommandBuffer},
		{"vkCmdBeginRenderPass", &this.cmdBeginRenderPass},
		{"vkCmdEndRenderPass", &this.cmdEndRenderPass},
		{"vkQueueSubmit", &this.queueSubmit},
		{"vkDeviceWaitIdle", &this.deviceWaitIdle},
		{"vkCreateSemaphore", &this.createSemaphore},
		{"vkDestroySemaphore", &this.destroySemaphore},
		{"vkCreateFence", &this.createFence},
		{"vkDestroyFence", &this.destroyFence},
		{"vkWaitForFences", &this.waitForFences},
		{"vkResetFences", &this.resetFences},
		{"vkFreeCommandBuffers", &this.freeCommandBuffers},
		{"vkCreateShaderModule", &this.createShaderModule},
		{"vkDestroyShaderModule", &this.destroyShaderModule},
		{"vkCreatePipelineLayout", &this.createPipelineLayout},
		{"vkDestroyPipelineLayout", &this.destroyPipelineLayout},
		{"vkCreateGraphicsPipelines", &this.createGraphicsPipelines},
		{"vkDestroyPipeline", &this.destroyPipeline},
		{"vkCmdBindPipeline", &this.cmdBindPipeline},
		{"vkCmdSetViewport", &this.cmdSetViewport},
		{"vkCmdSetScissor", &this.cmdSetScissor},
		{"vkCmdDraw", &this.cmdDraw},
		{"vkCmdBindVertexBuffers", &this.cmdBindVertexBuffers},
		{"vkCmdBindIndexBuffer", &this.cmdBindIndexBuffer},
		{"vkCmdDrawIndexed", &this.cmdDrawIndexed},
		{"vkCreateBuffer", &this.createBuffer},
		{"vkDestroyBuffer", &this.destroyBuffer},
		{"vkGetBufferMemoryRequirements", &this.getBufferMemoryRequirements},
		{"vkAllocateMemory", &this.allocateMemory},
		{"vkFreeMemory", &this.freeMemory},
		{"vkBindBufferMemory", &this.bindBufferMemory},
		{"vkMapMemory", &this.mapMemory},
		{"vkUnmapMemory", &this.unmapMemory},
		{"vkCreateDescriptorSetLayout", &this.createDescriptorSetLayout},
		{"vkDestroyDescriptorSetLayout", &this.destroyDescriptorSetLayout},
		{"vkCreateDescriptorPool", &this.createDescriptorPool},
		{"vkDestroyDescriptorPool", &this.destroyDescriptorPool},
		{"vkAllocateDescriptorSets", &this.allocateDescriptorSets},
		{"vkUpdateDescriptorSets", &this.updateDescriptorSets},
		{"vkCmdBindDescriptorSets", &this.cmdBindDescriptorSets},
		{"vkCreateComputePipelines", &this.createComputePipelines},
		{"vkCmdDispatch", &this.cmdDispatch},
		{"vkCmdPipelineBarrier", &this.cmdPipelineBarrier},
		{"vkCmdCopyBuffer", &this.cmdCopyBuffer},
		{"vkCreateQueryPool", &this.createQueryPool},
		{"vkDestroyQueryPool", &this.destroyQueryPool},
		{"vkCmdResetQueryPool", &this.cmdResetQueryPool},
		{"vkCmdBeginQuery", &this.cmdBeginQuery},
		{"vkCmdEndQuery", &this.cmdEndQuery},
		{"vkCmdCopyQueryPoolResults", &this.cmdCopyQueryPoolResults},
		{"vkCmdWriteTimestamp", &this.cmdWriteTimestamp},
	} {
		if err := must(x.n, x.p); err != nil {
			return err
		}
	}
	return nil
}

func (this *Device) Queue() hal.Queue { return this.queue }

func (this *Device) CreateTexture(w, h, depth, mips, samples uint32, dimension, format string, usage uint32) (hal.Texture, error) {
	return &Texture{width: w, height: h, format: format}, nil
}
func (this *Device) CreateShaderModule(code string) (hal.ShaderModule, error) {
	return &ShaderModule{code: code}, nil
}
func (this *Device) CreateCommandEncoder() (hal.CommandEncoder, error) {
	return &CommandEncoder{dev: this}, nil
}
func (this *Device) Destroy() {
	if this == nil {
		return
	}
	if this.device != 0 && this.inst != nil && this.inst.destroyDevice != 0 {
		vkCall(this.deviceWaitIdle, this.device)
		for _, s := range this.surfaces {
			if s != nil {
				s.destroySwapchain()
			}
		}
		this.surfaces = nil
		for _, p := range this.descPools {
			if p != 0 {
				vkCall(this.destroyDescriptorPool, this.device, p, 0)
			}
		}
		this.descPools = nil
		for _, l := range this.pipeLayouts {
			if l != 0 {
				vkCall(this.destroyPipelineLayout, this.device, l, 0)
			}
		}
		this.pipeLayouts = nil
		for _, l := range this.descSetLayouts {
			if l != 0 {
				vkCall(this.destroyDescriptorSetLayout, this.device, l, 0)
			}
		}
		this.descSetLayouts = nil
		if this.computePool != 0 {
			vkCall(this.destroyCommandPool, this.device, this.computePool, 0)
			this.computePool = 0
		}
		vkCall(this.inst.destroyDevice, this.device, 0)
		this.device = 0
		this.queueObj = 0
	}
}
func (this *Device) Label() string { return this.label }

// Queue 提交命令。基于 Surface 的帧在 Surface.Present 中提交
// （需要图像获取与呈现信号量）。计算用 CommandBuffer 会设置 needsSubmit。
func (this *Queue) Submit(bufs ...hal.CommandBuffer) {
	if this == nil || this.dev == nil {
		return
	}
	d := this.dev
	for _, b := range bufs {
		cb, ok := b.(*CommandBuffer)
		if !ok || cb == nil || !cb.needsSubmit || cb.buf == 0 {
			continue
		}
		submit := vkSubmitInfo{
			SType:              vkStructureTypeSubmitInfo,
			CommandBufferCount: 1,
			PCommandBuffers:    ptr(unsafe.Pointer(&cb.buf)),
		}
		r, _ := vkCall(d.queueSubmit, d.queueObj, 1, ptr(unsafe.Pointer(&submit)), 0)
		keep(submit, cb.buf)
		_ = vkResult(r)
		vkCall(d.deviceWaitIdle, d.device)
	}
}

func (this *Queue) GetTimestampPeriod() float64 {
	if this == nil || this.dev == nil {
		return 0
	}
	return this.dev.timestampPeriod
}

type Texture struct {
	width, height uint32
	format        string
	image         uintptr
	view          uintptr
	index         uint32
	surface       *Surface
}

func (this *Texture) CreateView() (hal.TextureView, error) { return &TextureView{tex: this}, nil }
func (this *Texture) Width() uint32                        { return this.width }
func (this *Texture) Height() uint32                       { return this.height }
func (this *Texture) Format() string                       { return this.format }
func (this *Texture) SampleCount() uint32                  { return 1 }
func (this *Texture) Destroy()                             {}

type TextureView struct{ tex *Texture }
type ShaderModule struct{ code string }

// RenderPipeline 为对外 HAL API 包装图形 Pipeline。
type RenderPipeline struct {
	pipe *Pipeline
}

type Queue struct{ dev *Device }

type CommandBuffer struct {
	dev         *Device
	buf         uintptr
	needsSubmit bool
}

type CommandEncoder struct {
	dev         *Device
	cmd         uintptr
	pool        uintptr
	pass        *RenderPass
	compute     *ComputePass
	copies      []bufferCopy
	resolves    []queryResolve
	timestamps  []timestampWrite
	closed      bool
	needsSubmit bool
}

func (this *CommandEncoder) BeginRenderPass(views []hal.TextureView, clearR, clearG, clearB, clearA float64, loadClear bool, depthView hal.TextureView, depthClear float64, depthLoadClear bool, stencilClear uint32, stencilLoadClear bool, resolveView hal.TextureView) hal.RenderPassEncoder {
	_ = depthView
	_ = depthClear
	_ = depthLoadClear
	_ = stencilClear
	_ = stencilLoadClear
	_ = resolveView
	pass := &RenderPass{enc: this, clearR: clearR, clearG: clearG, clearB: clearB, clearA: clearA, loadClear: loadClear}
	if len(views) > 0 {
		if tv, ok := views[0].(*TextureView); ok {
			pass.view = tv
		}
	}
	this.pass = pass
	return pass
}

func (this *CommandEncoder) BeginComputePass() hal.ComputePassEncoder {
	p := &ComputePass{enc: this}
	this.compute = p
	return p
}

func (this *CommandEncoder) CopyBufferToBuffer(src hal.Buffer, srcOff uint64, dst hal.Buffer, dstOff, size uint64) error {
	sb, ok1 := src.(*Buffer)
	db, ok2 := dst.(*Buffer)
	if !ok1 || !ok2 || sb == nil || db == nil || sb.buffer == 0 || db.buffer == 0 {
		return fmt.Errorf("vulkan: CopyBufferToBuffer invalid buffers")
	}
	if size == 0 {
		return nil
	}
	this.copies = append(this.copies, bufferCopy{src: sb, dst: db, srcOff: srcOff, dstOff: dstOff, size: size})
	return nil
}

func (this *CommandEncoder) WriteTimestamp(qsIn hal.QuerySet, queryIndex uint32) error {
	if this == nil || this.closed {
		return fmt.Errorf("vulkan: invalid command encoder")
	}
	q, ok := qsIn.(*QuerySet)
	if !ok || q == nil || q.pool == 0 {
		return fmt.Errorf("vulkan: invalid query set")
	}
	if q.typ != "timestamp" {
		return fmt.Errorf("vulkan: WriteTimestamp requires timestamp query set")
	}
	if queryIndex >= q.count {
		return fmt.Errorf("vulkan: WriteTimestamp out of range")
	}
	after := this.compute != nil && this.compute.hasDispatch
	this.timestamps = append(this.timestamps, timestampWrite{qs: q, index: queryIndex, afterCompute: after})
	return nil
}

func (this *CommandEncoder) Finish() (hal.CommandBuffer, error) {
	if this.closed {
		return nil, fmt.Errorf("vulkan: encoder finished")
	}
	this.closed = true
	if this.pass != nil && this.pass.view != nil && this.pass.view.tex != nil && this.pass.view.tex.surface != nil {
		if err := this.pass.view.tex.surface.recordClear(this.pass); err != nil {
			return nil, err
		}
	}
	needCompute := (this.compute != nil && this.compute.hasDispatch) ||
		len(this.copies) > 0 ||
		len(this.timestamps) > 0 ||
		len(this.resolves) > 0
	if needCompute {
		if err := this.recordComputeWork(); err != nil {
			return nil, err
		}
	}
	return &CommandBuffer{dev: this.dev, buf: this.cmd, needsSubmit: this.needsSubmit}, nil
}

type RenderPass struct {
	enc                            *CommandEncoder
	view                           *TextureView
	clearR, clearG, clearB, clearA float64
	loadClear                      bool
	ended                          bool
	pipeline                       *RenderPipeline
	drawVertexCount                uint32
	drawInstanceCount              uint32
	drawFirstVertex                uint32
	drawFirstInstance              uint32
	hasDraw                        bool
	hasDrawIndexed                 bool
	indexCount                     uint32
	indexFirst                     uint32
	indexBaseVertex                int32
	indexFirstInstance             uint32
	indexBuf                       *Buffer
	indexOffset                    uint64
	indexType                      uint32 // VK_INDEX_TYPE_*（索引类型）
	indexBound                     bool
	vertexSlots                    [8]struct {
		buf    *Buffer
		offset uint64
		bound  bool
	}
	bindGroups [4]struct {
		group *bindGroup
		bound bool
	}
	occlusionQS      *QuerySet
	occlusionIndex   uint32
	occlusionStarted bool
	occlusionEnded   bool
}

func (this *RenderPass) SetPipeline(rp hal.RenderPipeline) {
	if r, ok := rp.(*RenderPipeline); ok {
		this.pipeline = r
	}
}

func (this *RenderPass) SetBindGroup(index uint32, group hal.BindGroup, dynamicOffsets []uint32) {
	_ = dynamicOffsets
	if int(index) >= len(this.bindGroups) {
		return
	}
	if group == nil {
		this.bindGroups[index].bound = false
		this.bindGroups[index].group = nil
		return
	}
	bg, ok := group.(*bindGroup)
	if !ok || bg == nil || bg.set == 0 {
		return
	}
	this.bindGroups[index].group = bg
	this.bindGroups[index].bound = true
}

func (this *RenderPass) SetVertexBuffer(slot uint32, buffer hal.Buffer, offset, size uint64) {
	_ = size
	if int(slot) >= len(this.vertexSlots) {
		return
	}
	if buffer == nil {
		this.vertexSlots[slot].bound = false
		this.vertexSlots[slot].buf = nil
		return
	}
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil || buf.buffer == 0 {
		return
	}
	this.vertexSlots[slot].buf = buf
	this.vertexSlots[slot].offset = offset
	this.vertexSlots[slot].bound = true
}

func (this *RenderPass) SetIndexBuffer(buffer hal.Buffer, format string, offset, size uint64) {
	_ = size
	if buffer == nil {
		this.indexBound = false
		this.indexBuf = nil
		return
	}
	buf, ok := buffer.(*Buffer)
	if !ok || buf == nil || buf.buffer == 0 {
		return
	}
	switch format {
	case "uint32":
		this.indexType = vkIndexTypeUint32
	case "uint16", "":
		this.indexType = vkIndexTypeUint16
	default:
		return
	}
	this.indexBuf = buf
	this.indexOffset = offset
	this.indexBound = true
}

func (this *RenderPass) SetStencilReference(uint32) {}

func (this *RenderPass) Draw(vertexCount, instanceCount, firstVertex, firstInstance uint32) {
	if instanceCount == 0 {
		instanceCount = 1
	}
	this.hasDraw = true
	this.hasDrawIndexed = false
	this.drawVertexCount = vertexCount
	this.drawInstanceCount = instanceCount
	this.drawFirstVertex = firstVertex
	this.drawFirstInstance = firstInstance
}

func (this *RenderPass) DrawIndexed(indexCount, instanceCount, firstIndex uint32, baseVertex int32, firstInstance uint32) {
	if instanceCount == 0 {
		instanceCount = 1
	}
	this.hasDrawIndexed = true
	this.hasDraw = false
	this.indexCount = indexCount
	this.drawInstanceCount = instanceCount
	this.indexFirst = firstIndex
	this.indexBaseVertex = baseVertex
	this.indexFirstInstance = firstInstance
}

func (this *RenderPass) End() { this.ended = true }

type stubComputePass struct{}

func (this *stubComputePass) SetPipeline(hal.ComputePipeline)              {}
func (this *stubComputePass) SetBindGroup(uint32, hal.BindGroup, []uint32) {}
func (this *stubComputePass) Dispatch(uint32, uint32, uint32)              {}
func (this *stubComputePass) End()                                         {}

// Surface 持有 VkSurfaceKHR 与交换链状态（L1）。
type Surface struct {
	inst      *Instance
	vkSurface uintptr
	hwnd      uintptr
	display   uintptr
	window    uintptr

	device       *Device
	swapchain    uintptr
	format       uint32
	colorSpace   uint32
	extent       vkExtent2D
	images       []uintptr
	views        []uintptr
	framebuffers []uintptr
	renderPass   uintptr
	cmdPool      uintptr
	cmdBufs      []uintptr
	imageAvail   []uintptr // 信号量
	renderDone   []uintptr
	fences       []uintptr
	frameIndex   uint32
	imageIndex   uint32
	configured   bool
	formatName   string
	acquired     *Texture
}

func (this *Surface) destroySwapchain() {
	if this.device == nil || this.device.device == 0 {
		return
	}
	d := this.device
	vkCall(d.deviceWaitIdle, d.device)
	for _, f := range this.fences {
		if f != 0 {
			vkCall(d.destroyFence, d.device, f, 0)
		}
	}
	for _, sem := range this.imageAvail {
		if sem != 0 {
			vkCall(d.destroySemaphore, d.device, sem, 0)
		}
	}
	for _, sem := range this.renderDone {
		if sem != 0 {
			vkCall(d.destroySemaphore, d.device, sem, 0)
		}
	}
	if this.cmdPool != 0 {
		vkCall(d.destroyCommandPool, d.device, this.cmdPool, 0)
		this.cmdPool = 0
	}
	for _, fb := range this.framebuffers {
		if fb != 0 {
			vkCall(d.destroyFramebuffer, d.device, fb, 0)
		}
	}
	for _, v := range this.views {
		if v != 0 {
			vkCall(d.destroyImageView, d.device, v, 0)
		}
	}
	if this.renderPass != 0 {
		vkCall(d.destroyRenderPass, d.device, this.renderPass, 0)
		this.renderPass = 0
	}
	if this.swapchain != 0 {
		vkCall(d.destroySwapchainKHR, d.device, this.swapchain, 0)
		this.swapchain = 0
	}
	this.images = nil
	this.views = nil
	this.framebuffers = nil
	this.cmdBufs = nil
	this.imageAvail = nil
	this.renderDone = nil
	this.fences = nil
}

func (this *Surface) Destroy() {
	this.destroySwapchain()
	if this.vkSurface != 0 && this.inst != nil && this.inst.destroySurfaceKHR != 0 {
		vkCall(this.inst.destroySurfaceKHR, this.inst.handle, this.vkSurface, 0)
		this.vkSurface = 0
	}
}

func (this *Surface) Configure(device hal.Device, format string, width, height, usage uint32) error {
	dev, ok := device.(*Device)
	if !ok || dev == nil || dev.device == 0 {
		return fmt.Errorf("vulkan: Configure needs vulkan Device")
	}
	if this.vkSurface == 0 {
		return fmt.Errorf("vulkan: nil VkSurfaceKHR")
	}
	this.destroySwapchain()
	this.device = dev
	attached := false
	for _, x := range dev.surfaces {
		if x == this {
			attached = true
			break
		}
	}
	if !attached {
		dev.surfaces = append(dev.surfaces, this)
	}
	this.formatName = format
	if width == 0 {
		width = 1
	}
	if height == 0 {
		height = 1
	}

	var caps vkSurfaceCapabilitiesKHR
	r, _ := vkCall(this.inst.getPhysicalDeviceSurfaceCaps, dev.physical, this.vkSurface, ptr(unsafe.Pointer(&caps)))
	if err := vkResult(r); err != nil {
		return fmt.Errorf("vkGetPhysicalDeviceSurfaceCapabilitiesKHR: %w", err)
	}
	extent := vkExtent2D{Width: width, Height: height}
	if caps.CurrentExtent.Width != ^uint32(0) {
		extent = caps.CurrentExtent
	} else {
		if extent.Width < caps.MinImageExtent.Width {
			extent.Width = caps.MinImageExtent.Width
		}
		if extent.Height < caps.MinImageExtent.Height {
			extent.Height = caps.MinImageExtent.Height
		}
		if caps.MaxImageExtent.Width > 0 && extent.Width > caps.MaxImageExtent.Width {
			extent.Width = caps.MaxImageExtent.Width
		}
		if caps.MaxImageExtent.Height > 0 && extent.Height > caps.MaxImageExtent.Height {
			extent.Height = caps.MaxImageExtent.Height
		}
	}
	this.extent = extent

	imgCount := caps.MinImageCount + 1
	if caps.MaxImageCount > 0 && imgCount > caps.MaxImageCount {
		imgCount = caps.MaxImageCount
	}

	vkFmt, colorSpace, err := this.chooseFormat(format)
	if err != nil {
		return err
	}
	this.format = vkFmt
	this.colorSpace = colorSpace
	presentMode := this.choosePresentMode()

	sci := vkSwapchainCreateInfoKHR{
		SType:            vkStructureTypeSwapchainCreateInfoKHR,
		Surface:          this.vkSurface,
		MinImageCount:    imgCount,
		ImageFormat:      vkFmt,
		ImageColorSpace:  colorSpace,
		ImageExtent:      extent,
		ImageArrayLayers: 1,
		ImageUsage:       vkImageUsageColorAttachmentBit,
		ImageSharingMode: vkSharingModeExclusive,
		PreTransform:     caps.CurrentTransform,
		CompositeAlpha:   vkCompositeAlphaOpaqueBitKHR,
		PresentMode:      presentMode,
		Clipped:          1,
	}
	if sci.PreTransform == 0 {
		sci.PreTransform = vkSurfaceTransformIdentityBitKHR
	}
	var swap uintptr
	r, _ = vkCall(dev.createSwapchainKHR, dev.device, ptr(unsafe.Pointer(&sci)), 0, ptr(unsafe.Pointer(&swap)))
	keep(sci)
	if err := vkResult(r); err != nil {
		return fmt.Errorf("vkCreateSwapchainKHR: %w", err)
	}
	this.swapchain = swap

	var n uint32
	vkCall(dev.getSwapchainImagesKHR, dev.device, swap, ptr(unsafe.Pointer(&n)), 0)
	this.images = make([]uintptr, n)
	vkCall(dev.getSwapchainImagesKHR, dev.device, swap, ptr(unsafe.Pointer(&n)), ptr(unsafe.Pointer(&this.images[0])))
	this.images = this.images[:n]

	if err := this.createRenderPass(); err != nil {
		return err
	}
	this.views = make([]uintptr, n)
	this.framebuffers = make([]uintptr, n)
	for i := uint32(0); i < n; i++ {
		view, err := this.createImageView(this.images[i])
		if err != nil {
			return err
		}
		this.views[i] = view
		fb, err := this.createFramebuffer(view)
		if err != nil {
			return err
		}
		this.framebuffers[i] = fb
	}
	if err := this.createSync(n); err != nil {
		return err
	}
	this.configured = true
	this.frameIndex = 0
	return nil
}

func (this *Surface) chooseFormat(want string) (uint32, uint32, error) {
	var count uint32
	vkCall(this.inst.getPhysicalDeviceSurfaceFormats, this.device.physical, this.vkSurface, ptr(unsafe.Pointer(&count)), 0)
	if count == 0 {
		return 0, 0, fmt.Errorf("vulkan: no surface formats")
	}
	fmts := make([]vkSurfaceFormatKHR, count)
	vkCall(this.inst.getPhysicalDeviceSurfaceFormats, this.device.physical, this.vkSurface, ptr(unsafe.Pointer(&count)), ptr(unsafe.Pointer(&fmts[0])))
	keep(fmts)
	prefer := uint32(vkFormatB8G8R8A8Unorm)
	if want == "rgba8unorm" {
		prefer = vkFormatR8G8B8A8Unorm
	}
	for _, f := range fmts[:count] {
		if f.Format == prefer {
			return f.Format, f.ColorSpace, nil
		}
	}
	// 任意 8 位 UNORM 格式
	for _, f := range fmts[:count] {
		if f.Format == vkFormatB8G8R8A8Unorm || f.Format == vkFormatR8G8B8A8Unorm {
			return f.Format, f.ColorSpace, nil
		}
	}
	return fmts[0].Format, fmts[0].ColorSpace, nil
}

func (this *Surface) choosePresentMode() uint32 {
	var count uint32
	vkCall(this.inst.getPhysicalDeviceSurfaceModes, this.device.physical, this.vkSurface, ptr(unsafe.Pointer(&count)), 0)
	if count == 0 {
		return vkPresentModeFIFOKHR
	}
	modes := make([]uint32, count)
	vkCall(this.inst.getPhysicalDeviceSurfaceModes, this.device.physical, this.vkSurface, ptr(unsafe.Pointer(&count)), ptr(unsafe.Pointer(&modes[0])))
	keep(modes)
	for _, m := range modes[:count] {
		if m == vkPresentModeMailboxKHR {
			return m
		}
	}
	return vkPresentModeFIFOKHR
}

func (this *Surface) createImageView(image uintptr) (uintptr, error) {
	ci := vkImageViewCreateInfo{
		SType:    vkStructureTypeImageViewCreateInfo,
		Image:    image,
		ViewType: vkImageViewType2D,
		Format:   this.format,
	}
	ci.SubresourceRange.AspectMask = vkImageAspectColorBit
	ci.SubresourceRange.LevelCount = 1
	ci.SubresourceRange.LayerCount = 1
	var view uintptr
	r, _ := vkCall(this.device.createImageView, this.device.device, ptr(unsafe.Pointer(&ci)), 0, ptr(unsafe.Pointer(&view)))
	keep(ci)
	if err := vkResult(r); err != nil {
		return 0, fmt.Errorf("vkCreateImageView: %w", err)
	}
	return view, nil
}

func (this *Surface) createRenderPass() error {
	att := vkAttachmentDescription{
		Format:         this.format,
		Samples:        1,
		LoadOp:         vkAttachmentLoadOpClear,
		StoreOp:        vkAttachmentStoreOpStore,
		StencilLoadOp:  vkAttachmentLoadOpDontCare,
		StencilStoreOp: vkAttachmentStoreOpDontCare,
		InitialLayout:  vkImageLayoutUndefined,
		FinalLayout:    vkImageLayoutPresentSrcKHR,
	}
	ref := vkAttachmentReference{Attachment: 0, Layout: vkImageLayoutColorAttachmentOptimal}
	sub := vkSubpassDescription{
		PipelineBindPoint:    vkPipelineBindPointGraphics,
		ColorAttachmentCount: 1,
		PColorAttachments:    ptr(unsafe.Pointer(&ref)),
	}
	dep := vkSubpassDependency{
		SrcSubpass:    vkSubpassExternal,
		DstSubpass:    0,
		SrcStageMask:  vkPipelineStageColorAttachmentOutputBit,
		DstStageMask:  vkPipelineStageColorAttachmentOutputBit,
		DstAccessMask: vkAccessColorAttachmentWriteBit,
	}
	ci := vkRenderPassCreateInfo{
		SType:           vkStructureTypeRenderPassCreateInfo,
		AttachmentCount: 1,
		PAttachments:    ptr(unsafe.Pointer(&att)),
		SubpassCount:    1,
		PSubpasses:      ptr(unsafe.Pointer(&sub)),
		DependencyCount: 1,
		PDependencies:   ptr(unsafe.Pointer(&dep)),
	}
	var rp uintptr
	r, _ := vkCall(this.device.createRenderPass, this.device.device, ptr(unsafe.Pointer(&ci)), 0, ptr(unsafe.Pointer(&rp)))
	keep(att, ref, sub, dep, ci)
	if err := vkResult(r); err != nil {
		return fmt.Errorf("vkCreateRenderPass: %w", err)
	}
	this.renderPass = rp
	return nil
}

func (this *Surface) createFramebuffer(view uintptr) (uintptr, error) {
	ci := vkFramebufferCreateInfo{
		SType:           vkStructureTypeFramebufferCreateInfo,
		RenderPass:      this.renderPass,
		AttachmentCount: 1,
		PAttachments:    ptr(unsafe.Pointer(&view)),
		Width:           this.extent.Width,
		Height:          this.extent.Height,
		Layers:          1,
	}
	var fb uintptr
	r, _ := vkCall(this.device.createFramebuffer, this.device.device, ptr(unsafe.Pointer(&ci)), 0, ptr(unsafe.Pointer(&fb)))
	keep(ci, view)
	if err := vkResult(r); err != nil {
		return 0, fmt.Errorf("vkCreateFramebuffer: %w", err)
	}
	return fb, nil
}

func (this *Surface) createSync(n uint32) error {
	d := this.device
	pci := vkCommandPoolCreateInfo{
		SType:            vkStructureTypeCommandPoolCreateInfo,
		Flags:            vkCommandPoolCreateResetCommandBufferBit,
		QueueFamilyIndex: d.gfxFamily,
	}
	var pool uintptr
	r, _ := vkCall(d.createCommandPool, d.device, ptr(unsafe.Pointer(&pci)), 0, ptr(unsafe.Pointer(&pool)))
	keep(pci)
	if err := vkResult(r); err != nil {
		return fmt.Errorf("vkCreateCommandPool: %w", err)
	}
	this.cmdPool = pool

	this.cmdBufs = make([]uintptr, n)
	alloc := vkCommandBufferAllocateInfo{
		SType:              vkStructureTypeCommandBufferAllocateInfo,
		CommandPool:        pool,
		Level:              vkCommandBufferLevelPrimary,
		CommandBufferCount: n,
	}
	r, _ = vkCall(d.allocateCommandBuffers, d.device, ptr(unsafe.Pointer(&alloc)), ptr(unsafe.Pointer(&this.cmdBufs[0])))
	keep(alloc)
	if err := vkResult(r); err != nil {
		return fmt.Errorf("vkAllocateCommandBuffers: %w", err)
	}

	this.imageAvail = make([]uintptr, n)
	this.renderDone = make([]uintptr, n)
	this.fences = make([]uintptr, n)
	sci := vkSemaphoreCreateInfo{SType: vkStructureTypeSemaphoreCreateInfo}
	fci := vkFenceCreateInfo{SType: vkStructureTypeFenceCreateInfo, Flags: vkFenceCreateSignaledBit}
	for i := uint32(0); i < n; i++ {
		r, _ = vkCall(d.createSemaphore, d.device, ptr(unsafe.Pointer(&sci)), 0, ptr(unsafe.Pointer(&this.imageAvail[i])))
		if err := vkResult(r); err != nil {
			return err
		}
		r, _ = vkCall(d.createSemaphore, d.device, ptr(unsafe.Pointer(&sci)), 0, ptr(unsafe.Pointer(&this.renderDone[i])))
		if err := vkResult(r); err != nil {
			return err
		}
		r, _ = vkCall(d.createFence, d.device, ptr(unsafe.Pointer(&fci)), 0, ptr(unsafe.Pointer(&this.fences[i])))
		if err := vkResult(r); err != nil {
			return err
		}
	}
	keep(sci, fci)
	return nil
}

func (this *Surface) Unconfigure() {
	this.destroySwapchain()
	this.configured = false
	this.acquired = nil
}

func (this *Surface) GetCurrentTexture() (hal.Texture, string, error) {
	if !this.configured || this.device == nil {
		return nil, "error", fmt.Errorf("vulkan: surface not configured")
	}
	d := this.device
	fi := this.frameIndex % uint32(len(this.fences))
	fence := this.fences[fi]
	r, _ := vkCall(d.waitForFences, d.device, 1, ptr(unsafe.Pointer(&fence)), 1, uintptr(^uint64(0)))
	if err := vkResult(r); err != nil {
		return nil, "error", err
	}
	vkCall(d.resetFences, d.device, 1, ptr(unsafe.Pointer(&fence)))

	var imgIndex uint32
	r, _ = vkCall(d.acquireNextImageKHR, d.device, this.swapchain, uintptr(^uint64(0)), this.imageAvail[fi], 0, ptr(unsafe.Pointer(&imgIndex)))
	if err := vkResult(r); err != nil {
		return nil, "error", fmt.Errorf("vkAcquireNextImageKHR: %w", err)
	}
	this.imageIndex = imgIndex
	tex := &Texture{
		width:   this.extent.Width,
		height:  this.extent.Height,
		format:  this.formatName,
		image:   this.images[imgIndex],
		view:    this.views[imgIndex],
		index:   imgIndex,
		surface: this,
	}
	this.acquired = tex
	return tex, "success", nil
}

func (this *Surface) recordClear(pass *RenderPass) error {
	if this.acquired == nil {
		return fmt.Errorf("vulkan: no acquired image")
	}
	d := this.device
	fi := this.frameIndex % uint32(len(this.cmdBufs))
	cmd := this.cmdBufs[fi]
	begin := vkCommandBufferBeginInfo{SType: vkStructureTypeCommandBufferBeginInfo}
	r, _ := vkCall(d.beginCommandBuffer, cmd, ptr(unsafe.Pointer(&begin)))
	keep(begin)
	if err := vkResult(r); err != nil {
		return err
	}
	clear := vkClearValue{Color: vkClearColorValue{Float32: [4]float32{
		float32(pass.clearR), float32(pass.clearG), float32(pass.clearB), float32(pass.clearA),
	}}}
	rpbi := vkRenderPassBeginInfo{
		SType:       vkStructureTypeRenderPassBeginInfo,
		RenderPass:  this.renderPass,
		Framebuffer: this.framebuffers[this.imageIndex],
		RenderArea: vkRect2D{
			Extent: this.extent,
		},
		ClearValueCount: 1,
		PClearValues:    ptr(unsafe.Pointer(&clear)),
	}
	vkCall(d.cmdBeginRenderPass, cmd, ptr(unsafe.Pointer(&rpbi)), vkSubpassContentsInline)
	if pass.occlusionStarted && pass.occlusionQS != nil && pass.occlusionQS.pool != 0 {
		vkCall(d.cmdResetQueryPool, cmd, pass.occlusionQS.pool, uintptr(pass.occlusionIndex), 1)
		vkCall(d.cmdBeginQuery, cmd, pass.occlusionQS.pool, uintptr(pass.occlusionIndex), 0)
	}
	wantDraw := pass.pipeline != nil && pass.pipeline.pipe != nil && pass.pipeline.pipe.pipeline != 0 &&
		(pass.hasDraw || pass.hasDrawIndexed)
	if wantDraw {
		vp := vkViewport{
			X: 0, Y: 0,
			Width: float32(this.extent.Width), Height: float32(this.extent.Height),
			MinDepth: 0, MaxDepth: 1,
		}
		sc := vkRect2D{Extent: this.extent}
		vkCall(d.cmdSetViewport, cmd, 0, 1, ptr(unsafe.Pointer(&vp)))
		vkCall(d.cmdSetScissor, cmd, 0, 1, ptr(unsafe.Pointer(&sc)))
		vkCall(d.cmdBindPipeline, cmd, vkPipelineBindPointGraphics, pass.pipeline.pipe.pipeline)
		for slot, bg := range pass.bindGroups {
			if !bg.bound || bg.group == nil || bg.group.set == 0 {
				continue
			}
			set := bg.group.set
			vkCall(d.cmdBindDescriptorSets, cmd, vkPipelineBindPointGraphics, pass.pipeline.pipe.layout, uintptr(slot), 1, ptr(unsafe.Pointer(&set)), 0, 0)
			keep(set)
		}
		for slot, vb := range pass.vertexSlots {
			if !vb.bound || vb.buf == nil || vb.buf.buffer == 0 {
				continue
			}
			buf := vb.buf.buffer
			off := vb.offset
			vkCall(d.cmdBindVertexBuffers, cmd, uintptr(slot), 1, ptr(unsafe.Pointer(&buf)), ptr(unsafe.Pointer(&off)))
			keep(buf, off)
		}
		if pass.hasDrawIndexed && pass.indexBound && pass.indexBuf != nil && pass.indexBuf.buffer != 0 {
			vkCall(d.cmdBindIndexBuffer, cmd, pass.indexBuf.buffer, uintptr(pass.indexOffset), uintptr(pass.indexType))
			vkCall(d.cmdDrawIndexed, cmd,
				uintptr(pass.indexCount),
				uintptr(pass.drawInstanceCount),
				uintptr(pass.indexFirst),
				uintptr(pass.indexBaseVertex),
				uintptr(pass.indexFirstInstance),
			)
		} else if pass.hasDraw {
			vkCall(d.cmdDraw, cmd, uintptr(pass.drawVertexCount), uintptr(pass.drawInstanceCount), uintptr(pass.drawFirstVertex), uintptr(pass.drawFirstInstance))
		}
		keep(vp, sc)
	}
	if pass.occlusionStarted && pass.occlusionQS != nil && pass.occlusionQS.pool != 0 {
		vkCall(d.cmdEndQuery, cmd, pass.occlusionQS.pool, uintptr(pass.occlusionIndex))
	}
	vkCall(d.cmdEndRenderPass, cmd)
	if pass.enc != nil {
		pass.enc.recordQueryResolves(cmd)
	}
	keep(clear, rpbi)
	r, _ = vkCall(d.endCommandBuffer, cmd)
	if err := vkResult(r); err != nil {
		return err
	}
	// 将命令缓冲区暂存到编码器，供 Submit 使用
	if pass.enc != nil {
		pass.enc.cmd = cmd
	}
	return nil
}

func (this *Surface) Present() error {
	if !this.configured || this.device == nil || this.acquired == nil {
		return fmt.Errorf("vulkan: nothing to present")
	}
	d := this.device
	fi := this.frameIndex % uint32(len(this.fences))
	cmd := this.cmdBufs[fi]
	waitStage := uint32(vkPipelineStageColorAttachmentOutputBit)
	waitSem := this.imageAvail[fi]
	sigSem := this.renderDone[fi]
	submit := vkSubmitInfo{
		SType:                vkStructureTypeSubmitInfo,
		WaitSemaphoreCount:   1,
		PWaitSemaphores:      ptr(unsafe.Pointer(&waitSem)),
		PWaitDstStageMask:    ptr(unsafe.Pointer(&waitStage)),
		CommandBufferCount:   1,
		PCommandBuffers:      ptr(unsafe.Pointer(&cmd)),
		SignalSemaphoreCount: 1,
		PSignalSemaphores:    ptr(unsafe.Pointer(&sigSem)),
	}
	r, _ := vkCall(d.queueSubmit, d.queueObj, 1, ptr(unsafe.Pointer(&submit)), this.fences[fi])
	keep(submit, waitSem, sigSem, cmd, waitStage)
	if err := vkResult(r); err != nil {
		return fmt.Errorf("vkQueueSubmit: %w", err)
	}

	imgIndex := this.imageIndex
	swap := this.swapchain
	present := vkPresentInfoKHR{
		SType:              vkStructureTypePresentInfoKHR,
		WaitSemaphoreCount: 1,
		PWaitSemaphores:    ptr(unsafe.Pointer(&sigSem)),
		SwapchainCount:     1,
		PSwapchains:        ptr(unsafe.Pointer(&swap)),
		PImageIndices:      ptr(unsafe.Pointer(&imgIndex)),
	}
	r, _ = vkCall(d.queuePresentKHR, d.queueObj, ptr(unsafe.Pointer(&present)))
	keep(present, swap, imgIndex, sigSem)
	if err := vkResult(r); err != nil {
		return fmt.Errorf("vkQueuePresentKHR: %w", err)
	}
	this.frameIndex++
	this.acquired = nil
	return nil
}

// ClearAndPresent 记录清屏并呈现（L1 辅助 / 测试用）。
func (this *Surface) ClearAndPresent(clearR, clearG, clearB, clearA float32) error {
	tex, _, err := this.GetCurrentTexture()
	if err != nil {
		return err
	}
	view, err := tex.CreateView()
	if err != nil {
		return err
	}
	enc, err := this.device.CreateCommandEncoder()
	if err != nil {
		return err
	}
	pass := enc.BeginRenderPass([]hal.TextureView{view}, float64(clearR), float64(clearG), float64(clearB), float64(clearA), true, nil, 0, false, 0, false, nil)
	pass.End()
	cmd, err := enc.Finish()
	if err != nil {
		return err
	}
	_ = cmd
	return this.Present()
}

func (this *Surface) Capabilities() hal.SurfaceCapabilities {
	return hal.SurfaceCapabilities{
		Formats: []string{"bgra8unorm", "rgba8unorm"}, PresentModes: []string{"fifo"}, AlphaModes: []string{"opaque"},
	}
}
