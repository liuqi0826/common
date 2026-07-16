//go:build (linux && !android) || windows

package vulkan

// L0 使用的 Vulkan 常量与结构体类型。
const (
	vkSuccess = 0

	vkStructureTypeApplicationInfo       = 0
	vkStructureTypeInstanceCreateInfo    = 1
	vkStructureTypeDeviceQueueCreateInfo = 2
	vkStructureTypeDeviceCreateInfo      = 3

	vkQueueGraphicsBit = 0x00000001
)

// 现代头文件中 VK_MAKE_API_VERSION(0,1,0,0) == 0x00400000；1.0.0 通常为 0x400000。
const vkAPIVersion10 = uint32(1)<<22 | uint32(0)<<12 | uint32(0)

type vkApplicationInfo struct {
	SType              uint32
	_                  uint32
	PNext              uintptr
	PApplicationName   uintptr
	ApplicationVersion uint32
	_                  uint32
	PEngineName        uintptr
	EngineVersion      uint32
	APIVersion         uint32
}

type vkInstanceCreateInfo struct {
	SType                   uint32
	_                       uint32
	PNext                   uintptr
	Flags                   uint32
	_                       uint32
	PApplicationInfo        uintptr
	EnabledLayerCount       uint32
	_                       uint32
	PPEnabledLayerNames     uintptr
	EnabledExtensionCount   uint32
	_                       uint32
	PPEnabledExtensionNames uintptr
}

type vkDeviceQueueCreateInfo struct {
	SType            uint32
	_                uint32
	PNext            uintptr
	Flags            uint32
	QueueFamilyIndex uint32
	QueueCount       uint32
	_                uint32
	PQueuePriorities uintptr
}

type vkDeviceCreateInfo struct {
	SType                   uint32
	_                       uint32
	PNext                   uintptr
	Flags                   uint32
	QueueCreateInfoCount    uint32
	PQueueCreateInfos       uintptr
	EnabledLayerCount       uint32
	_                       uint32
	PPEnabledLayerNames     uintptr
	EnabledExtensionCount   uint32
	_                       uint32
	PPEnabledExtensionNames uintptr
	PEnabledFeatures        uintptr
}

// vkQueueFamilyProperties 在 amd64 上为 24 字节。
type vkQueueFamilyProperties struct {
	QueueFlags                  uint32
	QueueCount                  uint32
	TimestampValidBits          uint32
	MinImageTransferGranularity [3]uint32
}

// physPropsHead 覆盖到 deviceName 为止的字段；调用方需分配足够大的缓冲区，
// 以便驱动能安全写入完整的 VkPhysicalDeviceProperties。
type physPropsHead struct {
	APIVersion    uint32
	DriverVersion uint32
	VendorID      uint32
	DeviceID      uint32
	DeviceType    uint32
	DeviceName    [256]byte
}

// VkPhysicalDeviceProperties（amd64）内 VkPhysicalDeviceLimits::timestampPeriod
// 的绝对字节偏移。Limits 在 16 字节 pipelineCacheUUID 之后按 8 字节对齐
// （偏移 292 处有 4 字节填充）。
const vkTimestampPeriodOffset = 720
