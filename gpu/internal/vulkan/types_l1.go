//go:build (linux && !android) || windows

package vulkan

// 交换链清屏所需的额外 Vulkan 常量与结构体（L1）。
const (
	vkStructureTypeSwapchainCreateInfoKHR    = 1000001000
	vkStructureTypePresentInfoKHR            = 1000001001
	vkStructureTypeRenderPassCreateInfo      = 38
	vkStructureTypeFramebufferCreateInfo     = 37
	vkStructureTypeCommandPoolCreateInfo     = 39
	vkStructureTypeCommandBufferAllocateInfo = 40
	vkStructureTypeCommandBufferBeginInfo    = 42
	vkStructureTypeRenderPassBeginInfo       = 43
	vkStructureTypeSubmitInfo                = 4
	vkStructureTypeSemaphoreCreateInfo       = 9
	vkStructureTypeFenceCreateInfo           = 8
	vkStructureTypeImageViewCreateInfo       = 15

	vkImageUsageColorAttachmentBit   = 0x00000010
	vkFormatB8G8R8A8Unorm            = 44
	vkFormatR8G8B8A8Unorm            = 37
	vkColorSpaceSRGBNonlinearKHR     = 0
	vkPresentModeFIFOKHR             = 2
	vkPresentModeMailboxKHR          = 1
	vkPresentModeImmediateKHR        = 0
	vkSharingModeExclusive           = 0
	vkCompositeAlphaOpaqueBitKHR     = 0x00000001
	vkSurfaceTransformIdentityBitKHR = 0x00000001

	vkImageViewType2D          = 1
	vkImageAspectColorBit      = 0x00000001
	vkComponentSwizzleIdentity = 0

	vkAttachmentLoadOpClear     = 1
	vkAttachmentLoadOpDontCare  = 2
	vkAttachmentStoreOpStore    = 0
	vkAttachmentStoreOpDontCare = 1

	vkImageLayoutUndefined              = 0
	vkImageLayoutColorAttachmentOptimal = 2
	vkImageLayoutPresentSrcKHR          = 1000001002

	vkPipelineBindPointGraphics = 0
	vkSubpassContentsInline     = 0

	vkPipelineStageColorAttachmentOutputBit = 0x00000400
	vkAccessColorAttachmentWriteBit         = 0x00000100

	vkCommandBufferLevelPrimary              = 0
	vkCommandPoolCreateResetCommandBufferBit = 0x00000002
	vkFenceCreateSignaledBit                 = 0x00000001

	vkSubpassExternal = ^uint32(0)
)

type vkExtent2D struct {
	Width  uint32
	Height uint32
}

type vkSurfaceCapabilitiesKHR struct {
	MinImageCount           uint32
	MaxImageCount           uint32
	CurrentExtent           vkExtent2D
	MinImageExtent          vkExtent2D
	MaxImageExtent          vkExtent2D
	MaxImageArrayLayers     uint32
	SupportedTransforms     uint32
	CurrentTransform        uint32
	SupportedCompositeAlpha uint32
	SupportedUsageFlags     uint32
}

type vkSurfaceFormatKHR struct {
	Format     uint32
	ColorSpace uint32
}

type vkSwapchainCreateInfoKHR struct {
	SType                 uint32
	_                     uint32
	PNext                 uintptr
	Flags                 uint32
	_                     uint32
	Surface               uintptr
	MinImageCount         uint32
	ImageFormat           uint32
	ImageColorSpace       uint32
	ImageExtent           vkExtent2D
	ImageArrayLayers      uint32
	ImageUsage            uint32
	ImageSharingMode      uint32
	QueueFamilyIndexCount uint32
	_                     uint32
	PQueueFamilyIndices   uintptr
	PreTransform          uint32
	CompositeAlpha        uint32
	PresentMode           uint32
	Clipped               uint32
	OldSwapchain          uintptr
}

type vkImageViewCreateInfo struct {
	SType            uint32
	_                uint32
	PNext            uintptr
	Flags            uint32
	_                uint32
	Image            uintptr
	ViewType         uint32
	Format           uint32
	Components       [4]uint32 // r,g,b,a 分量重排（swizzle）
	SubresourceRange struct {
		AspectMask     uint32
		BaseMipLevel   uint32
		LevelCount     uint32
		BaseArrayLayer uint32
		LayerCount     uint32
	}
}

type vkAttachmentDescription struct {
	Flags          uint32
	Format         uint32
	Samples        uint32
	LoadOp         uint32
	StoreOp        uint32
	StencilLoadOp  uint32
	StencilStoreOp uint32
	InitialLayout  uint32
	FinalLayout    uint32
}

type vkAttachmentReference struct {
	Attachment uint32
	Layout     uint32
}

type vkSubpassDescription struct {
	Flags                   uint32
	PipelineBindPoint       uint32
	InputAttachmentCount    uint32
	_                       uint32
	PInputAttachments       uintptr
	ColorAttachmentCount    uint32
	_                       uint32
	PColorAttachments       uintptr
	PResolveAttachments     uintptr
	PDepthStencilAttachment uintptr
	PreserveAttachmentCount uint32
	_                       uint32
	PPreserveAttachments    uintptr
}

type vkSubpassDependency struct {
	SrcSubpass      uint32
	DstSubpass      uint32
	SrcStageMask    uint32
	DstStageMask    uint32
	SrcAccessMask   uint32
	DstAccessMask   uint32
	DependencyFlags uint32
}

type vkRenderPassCreateInfo struct {
	SType           uint32
	_               uint32
	PNext           uintptr
	Flags           uint32
	AttachmentCount uint32
	PAttachments    uintptr
	SubpassCount    uint32
	_               uint32
	PSubpasses      uintptr
	DependencyCount uint32
	_               uint32
	PDependencies   uintptr
}

type vkFramebufferCreateInfo struct {
	SType           uint32
	_               uint32
	PNext           uintptr
	Flags           uint32
	_               uint32
	RenderPass      uintptr
	AttachmentCount uint32
	_               uint32
	PAttachments    uintptr
	Width           uint32
	Height          uint32
	Layers          uint32
}

type vkCommandPoolCreateInfo struct {
	SType            uint32
	_                uint32
	PNext            uintptr
	Flags            uint32
	QueueFamilyIndex uint32
}

type vkCommandBufferAllocateInfo struct {
	SType              uint32
	_                  uint32
	PNext              uintptr
	CommandPool        uintptr
	Level              uint32
	CommandBufferCount uint32
}

type vkCommandBufferBeginInfo struct {
	SType            uint32
	_                uint32
	PNext            uintptr
	Flags            uint32
	_                uint32
	PInheritanceInfo uintptr
}

type vkClearColorValue struct {
	Float32 [4]float32
}

type vkClearValue struct {
	Color vkClearColorValue
}

type vkRect2D struct {
	OffsetX int32
	OffsetY int32
	Extent  vkExtent2D
}

type vkRenderPassBeginInfo struct {
	SType           uint32
	_               uint32
	PNext           uintptr
	RenderPass      uintptr
	Framebuffer     uintptr
	RenderArea      vkRect2D
	ClearValueCount uint32
	_               uint32
	PClearValues    uintptr
}

type vkSemaphoreCreateInfo struct {
	SType uint32
	_     uint32
	PNext uintptr
	Flags uint32
}

type vkFenceCreateInfo struct {
	SType uint32
	_     uint32
	PNext uintptr
	Flags uint32
}

type vkSubmitInfo struct {
	SType                uint32
	_                    uint32
	PNext                uintptr
	WaitSemaphoreCount   uint32
	_                    uint32
	PWaitSemaphores      uintptr
	PWaitDstStageMask    uintptr
	CommandBufferCount   uint32
	_                    uint32
	PCommandBuffers      uintptr
	SignalSemaphoreCount uint32
	_                    uint32
	PSignalSemaphores    uintptr
}

type vkPresentInfoKHR struct {
	SType              uint32
	_                  uint32
	PNext              uintptr
	WaitSemaphoreCount uint32
	_                  uint32
	PWaitSemaphores    uintptr
	SwapchainCount     uint32
	_                  uint32
	PSwapchains        uintptr
	PImageIndices      uintptr
	PResults           uintptr
}
