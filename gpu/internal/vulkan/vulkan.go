//go:build (linux && !android) || windows

package vulkan

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"unsafe"

	"github.com/liuqi0826/common/gpu/internal/hal"
	"github.com/liuqi0826/common/platform/dl"
)

// Instance 包装 VkInstance。
type Instance struct {
	lib     *dl.Lib
	getProc uintptr
	handle  uintptr // VkInstance

	destroyInstance                 uintptr
	enumeratePhysicalDevices        uintptr
	getPhysicalDeviceProps          uintptr
	getPhysicalDeviceQueueFam       uintptr
	createDevice                    uintptr
	destroyDevice                   uintptr
	getDeviceQueue                  uintptr
	destroySurfaceKHR               uintptr
	getPhysicalDeviceSurfaceSupport uintptr
	getPhysicalDeviceSurfaceCaps    uintptr
	getPhysicalDeviceSurfaceFormats uintptr
	getPhysicalDeviceSurfaceModes   uintptr
	getPhysicalDeviceMemoryProps    uintptr
	createWin32SurfaceKHR           uintptr // Windows
	createXlibSurfaceKHR            uintptr // Linux
}

func openLoader() (*dl.Lib, error) {
	var names []string
	switch runtime.GOOS {
	case "windows":
		names = []string{"vulkan-1.dll"}
	default:
		names = []string{"libvulkan.so.1", "libvulkan.so"}
	}
	var last error
	for _, n := range names {
		lib, err := dl.Open(n)
		if err == nil {
			return lib, nil
		}
		last = err
	}
	return nil, last
}

func encodeCStringList(names []string) (uintptr, []uintptr, [][]byte) {
	if len(names) == 0 {
		return 0, nil, nil
	}
	ptrs := make([]uintptr, len(names))
	bufs := make([][]byte, len(names))
	for i, n := range names {
		p, b := cstr(n)
		ptrs[i] = ptr(unsafe.Pointer(p))
		bufs[i] = b
	}
	return ptr(unsafe.Pointer(&ptrs[0])), ptrs, bufs
}

// CreateInstance 创建带 surface 扩展的 Vulkan 实例（L0/L1）。
func CreateInstance(cfg *hal.InstanceConfig) (hal.Instance, error) {
	lib, err := openLoader()
	if err != nil {
		return nil, fmt.Errorf("vulkan: %w", err)
	}
	getProc, err := lib.Sym("vkGetInstanceProcAddr")
	if err != nil {
		lib.Close()
		return nil, err
	}
	createInstance, err := resolveGlobal(lib, getProc, "vkCreateInstance")
	if err != nil {
		lib.Close()
		return nil, err
	}

	appName, appBuf := cstr("gpu")
	engName, engBuf := cstr("gpu")
	app := vkApplicationInfo{
		SType:            vkStructureTypeApplicationInfo,
		PApplicationName: ptr(unsafe.Pointer(appName)),
		PEngineName:      ptr(unsafe.Pointer(engName)),
		APIVersion:       vkAPIVersion10,
	}
	extNames := platformSurfaceExtensions()
	extPtr, extPtrs, extBufs := encodeCStringList(extNames)
	ci := vkInstanceCreateInfo{
		SType:                   vkStructureTypeInstanceCreateInfo,
		PApplicationInfo:        ptr(unsafe.Pointer(&app)),
		EnabledExtensionCount:   uint32(len(extNames)),
		PPEnabledExtensionNames: extPtr,
	}
	var inst uintptr
	r, _ := vkCall(createInstance, ptr(unsafe.Pointer(&ci)), 0, ptr(unsafe.Pointer(&inst)))
	keep(appBuf, engBuf, app, ci, extPtrs, extBufs)
	if err := vkResult(r); err != nil {
		lib.Close()
		return nil, fmt.Errorf("vkCreateInstance: %w", err)
	}
	if inst == 0 {
		lib.Close()
		return nil, fmt.Errorf("vulkan: vkCreateInstance returned null")
	}

	i := &Instance{lib: lib, getProc: getProc, handle: inst}
	if err := i.resolveInstanceFns(); err != nil {
		i.destroy()
		return nil, err
	}
	return i, nil
}

func resolveGlobal(lib *dl.Lib, getProc uintptr, name string) (uintptr, error) {
	if p, err := lib.Sym(name); err == nil && p != 0 {
		return p, nil
	}
	n, buf := cstr(name)
	r, _ := vkCall(getProc, 0, ptr(unsafe.Pointer(n)))
	keep(buf)
	if r == 0 {
		return 0, fmt.Errorf("vulkan: missing %s", name)
	}
	return r, nil
}

func (this *Instance) instanceProc(name string) (uintptr, error) {
	n, buf := cstr(name)
	r, _ := vkCall(this.getProc, this.handle, ptr(unsafe.Pointer(n)))
	keep(buf)
	if r == 0 {
		return 0, fmt.Errorf("vulkan: missing instance proc %s", name)
	}
	return r, nil
}

func (this *Instance) resolveInstanceFns() error {
	var err error
	must := func(name string, dst *uintptr) error {
		*dst, err = this.instanceProc(name)
		return err
	}
	if err := must("vkDestroyInstance", &this.destroyInstance); err != nil {
		return err
	}
	if err := must("vkEnumeratePhysicalDevices", &this.enumeratePhysicalDevices); err != nil {
		return err
	}
	if err := must("vkGetPhysicalDeviceProperties", &this.getPhysicalDeviceProps); err != nil {
		return err
	}
	if err := must("vkGetPhysicalDeviceQueueFamilyProperties", &this.getPhysicalDeviceQueueFam); err != nil {
		return err
	}
	if err := must("vkCreateDevice", &this.createDevice); err != nil {
		return err
	}
	if err := must("vkDestroyDevice", &this.destroyDevice); err != nil {
		return err
	}
	if err := must("vkGetDeviceQueue", &this.getDeviceQueue); err != nil {
		return err
	}
	if err := must("vkDestroySurfaceKHR", &this.destroySurfaceKHR); err != nil {
		return err
	}
	if err := must("vkGetPhysicalDeviceSurfaceSupportKHR", &this.getPhysicalDeviceSurfaceSupport); err != nil {
		return err
	}
	if err := must("vkGetPhysicalDeviceSurfaceCapabilitiesKHR", &this.getPhysicalDeviceSurfaceCaps); err != nil {
		return err
	}
	if err := must("vkGetPhysicalDeviceSurfaceFormatsKHR", &this.getPhysicalDeviceSurfaceFormats); err != nil {
		return err
	}
	if err := must("vkGetPhysicalDeviceSurfacePresentModesKHR", &this.getPhysicalDeviceSurfaceModes); err != nil {
		return err
	}
	if err := must("vkGetPhysicalDeviceMemoryProperties", &this.getPhysicalDeviceMemoryProps); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		if err := must("vkCreateWin32SurfaceKHR", &this.createWin32SurfaceKHR); err != nil {
			return err
		}
	}
	if runtime.GOOS == "linux" {
		if err := must("vkCreateXlibSurfaceKHR", &this.createXlibSurfaceKHR); err != nil {
			return err
		}
	}
	return nil
}

func (this *Instance) destroy() {
	if this == nil {
		return
	}
	if this.handle != 0 && this.destroyInstance != 0 {
		vkCall(this.destroyInstance, this.handle, 0)
		this.handle = 0
	}
	if this.lib != nil {
		_ = this.lib.Close()
		this.lib = nil
	}
}

func (this *Instance) RequestAdapter(ctx context.Context, opts *hal.RequestAdapterOptions) (hal.Adapter, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	var count uint32
	r, _ := vkCall(this.enumeratePhysicalDevices, this.handle, ptr(unsafe.Pointer(&count)), 0)
	if err := vkResult(r); err != nil {
		return nil, fmt.Errorf("vkEnumeratePhysicalDevices: %w", err)
	}
	if count == 0 {
		return nil, fmt.Errorf("vulkan: no physical devices")
	}
	devs := make([]uintptr, count)
	r, _ = vkCall(this.enumeratePhysicalDevices, this.handle, ptr(unsafe.Pointer(&count)), ptr(unsafe.Pointer(&devs[0])))
	keep(devs)
	if err := vkResult(r); err != nil {
		return nil, fmt.Errorf("vkEnumeratePhysicalDevices: %w", err)
	}

	var surf uintptr
	if opts != nil && opts.CompatibleSurface != nil {
		if s, ok := opts.CompatibleSurface.(*Surface); ok {
			surf = s.vkSurface
		}
	}

	preferHigh := opts != nil && opts.PowerPreference == "high-performance"
	var (
		chosen       uintptr
		chosenProps  physPropsHead
		chosenFam    uint32
		chosenPeriod float32
		chosenTSBits uint32
		chosenScore  = -1
	)
	for _, pd := range devs[:count] {
		fam, tsBits, err := this.findGraphicsQueueFamily(pd, surf)
		if err != nil {
			continue
		}
		var buf [2048]byte
		vkCall(this.getPhysicalDeviceProps, pd, ptr(unsafe.Pointer(&buf[0])))
		h := (*physPropsHead)(unsafe.Pointer(&buf[0]))
		period := float32(0)
		if len(buf) >= vkTimestampPeriodOffset+4 {
			period = math.Float32frombits(binary.LittleEndian.Uint32(buf[vkTimestampPeriodOffset : vkTimestampPeriodOffset+4]))
		}
		score := 1
		if h.DeviceType == 2 {
			score += 100
		} else if h.DeviceType == 1 {
			score += 10
		}
		if preferHigh && h.DeviceType == 2 {
			score += 50
		}
		if score > chosenScore {
			chosenScore = score
			chosen = pd
			chosenProps = *h
			chosenFam = fam
			chosenPeriod = period
			chosenTSBits = tsBits
		}
	}
	if chosen == 0 {
		return nil, fmt.Errorf("vulkan: no suitable physical device")
	}
	return &Adapter{
		inst:               this,
		physical:           chosen,
		gfxFamily:          chosenFam,
		name:               goStringN(chosenProps.DeviceName[:]),
		vendorID:           chosenProps.VendorID,
		deviceID:           chosenProps.DeviceID,
		deviceType:         chosenProps.DeviceType,
		timestampPeriod:    chosenPeriod,
		timestampValidBits: chosenTSBits,
	}, nil
}

func (this *Instance) findGraphicsQueueFamily(phys, surface uintptr) (family uint32, timestampValidBits uint32, err error) {
	var count uint32
	vkCall(this.getPhysicalDeviceQueueFam, phys, ptr(unsafe.Pointer(&count)), 0)
	if count == 0 {
		return 0, 0, fmt.Errorf("vulkan: no queue families")
	}
	props := make([]vkQueueFamilyProperties, count)
	vkCall(this.getPhysicalDeviceQueueFam, phys, ptr(unsafe.Pointer(&count)), ptr(unsafe.Pointer(&props[0])))
	keep(props)
	for idx, p := range props[:count] {
		if p.QueueFlags&vkQueueGraphicsBit == 0 {
			continue
		}
		if surface != 0 {
			var supported uint32
			r, _ := vkCall(this.getPhysicalDeviceSurfaceSupport, phys, uintptr(idx), surface, ptr(unsafe.Pointer(&supported)))
			if err := vkResult(r); err != nil || supported == 0 {
				continue
			}
		}
		return uint32(idx), p.TimestampValidBits, nil
	}
	return 0, 0, fmt.Errorf("vulkan: no graphics(+present) queue family")
}

func (this *Instance) CreateSurface(desc *hal.SurfaceDescriptor) (hal.Surface, error) {
	if desc == nil {
		return nil, fmt.Errorf("vulkan: nil surface descriptor")
	}
	surf, err := this.createNativeSurface(desc)
	if err != nil {
		return nil, err
	}
	return &Surface{
		inst:      this,
		vkSurface: surf,
		hwnd:      desc.Handle.HWND,
		display:   desc.Handle.Display,
		window:    desc.Handle.Window,
	}, nil
}

func (this *Instance) HasWGSLLanguageFeature(string) bool { return false }
func (this *Instance) WGSLLanguageFeatures() []string     { return nil }

// Adapter 包装已选定的 VkPhysicalDevice。
type Adapter struct {
	inst               *Instance
	physical           uintptr
	gfxFamily          uint32
	name               string
	vendorID           uint32
	deviceID           uint32
	deviceType         uint32
	timestampPeriod    float32 // 每 tick 的纳秒数，来自 VkPhysicalDeviceLimits
	timestampValidBits uint32  // 来自图形队列族
}

func (this *Adapter) RequestDevice(ctx context.Context, desc *hal.DeviceDescriptor) (hal.Device, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	label := ""
	if desc != nil {
		label = desc.Label
	}
	prio := float32(1.0)
	qci := vkDeviceQueueCreateInfo{
		SType:            vkStructureTypeDeviceQueueCreateInfo,
		QueueFamilyIndex: this.gfxFamily,
		QueueCount:       1,
		PQueuePriorities: ptr(unsafe.Pointer(&prio)),
	}
	extPtr, extPtrs, extBufs := encodeCStringList([]string{"VK_KHR_swapchain"})
	dci := vkDeviceCreateInfo{
		SType:                   vkStructureTypeDeviceCreateInfo,
		QueueCreateInfoCount:    1,
		PQueueCreateInfos:       ptr(unsafe.Pointer(&qci)),
		EnabledExtensionCount:   1,
		PPEnabledExtensionNames: extPtr,
	}
	var dev uintptr
	r, _ := vkCall(this.inst.createDevice, this.physical, ptr(unsafe.Pointer(&dci)), 0, ptr(unsafe.Pointer(&dev)))
	keep(prio, qci, dci, extPtrs, extBufs)
	if err := vkResult(r); err != nil {
		return nil, fmt.Errorf("vkCreateDevice: %w", err)
	}
	if dev == 0 {
		return nil, fmt.Errorf("vulkan: vkCreateDevice returned null")
	}
	var queue uintptr
	vkCall(this.inst.getDeviceQueue, dev, uintptr(this.gfxFamily), 0, ptr(unsafe.Pointer(&queue)))

	d := &Device{
		inst:            this.inst,
		physical:        this.physical,
		device:          dev,
		queueObj:        queue,
		gfxFamily:       this.gfxFamily,
		label:           label,
		queue:           &Queue{},
		timestampPeriod: float64(this.timestampPeriod),
	}
	d.queue.dev = d
	if err := d.resolveDeviceFns(); err != nil {
		d.Destroy()
		return nil, err
	}
	return d, nil
}

func (this *Adapter) Features() []string {
	if this != nil && this.timestampValidBits > 0 && this.timestampPeriod > 0 {
		return []string{"timestamp-query"}
	}
	return nil
}
func (this *Adapter) Limits() hal.Limits {
	return hal.Limits{MaxTextureDimension2D: 16384, MaxBufferSize: 1 << 30, MaxBindGroups: 4, MaxColorAttachments: 8}
}
func (this *Adapter) Info() hal.AdapterInfo {
	return hal.AdapterInfo{
		Vendor:       fmt.Sprintf("0x%04X", this.vendorID),
		Device:       fmt.Sprintf("0x%04X", this.deviceID),
		Description:  this.name,
		BackendType:  "vulkan",
		Architecture: deviceTypeName(this.deviceType),
	}
}
func (this *Adapter) IsFallbackAdapter() bool { return false }

func deviceTypeName(t uint32) string {
	switch t {
	case 1:
		return "integrated-gpu"
	case 2:
		return "discrete-gpu"
	case 3:
		return "virtual-gpu"
	case 4:
		return "cpu"
	default:
		return "other"
	}
}
