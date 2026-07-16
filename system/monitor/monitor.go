// Package monitor 枚举系统显示器（不依赖窗口）。
package monitor

// VideoMode 显示器当前或可用的视频模式。
type VideoMode struct {
	Width       int
	Height      int
	RefreshRate int
}

// Monitor 表示一块已连接显示器（属性在枚举时缓存）。
type Monitor struct {
	name         string
	x, y         int
	widthMM      int
	heightMM     int
	workX, workY int
	workW, workH int
	mode         VideoMode
	scaleX       float64
	scaleY       float64
	primary      bool
}

// Name 人类可读名称。
func (this *Monitor) Name() string {
	if this == nil {
		return ""
	}
	return this.name
}

// Position 虚拟桌面左上角坐标。
func (this *Monitor) Position() (x, y int) {
	if this == nil {
		return 0, 0
	}
	return this.x, this.y
}

// PhysicalSize 物理尺寸（毫米）；未知时为 0。
func (this *Monitor) PhysicalSize() (widthMM, heightMM int) {
	if this == nil {
		return 0, 0
	}
	return this.widthMM, this.heightMM
}

// WorkArea 工作区（排除任务栏等）屏幕坐标与尺寸。
func (this *Monitor) WorkArea() (x, y, w, h int) {
	if this == nil {
		return 0, 0, 0, 0
	}
	return this.workX, this.workY, this.workW, this.workH
}

// VideoMode 当前视频模式。
func (this *Monitor) VideoMode() VideoMode {
	if this == nil {
		return VideoMode{}
	}
	return this.mode
}

// ContentScale DPI 相对 96 的缩放。
func (this *Monitor) ContentScale() (xScale, yScale float64) {
	if this == nil {
		return 1, 1
	}
	if this.scaleX <= 0 {
		return 1, 1
	}
	return this.scaleX, this.scaleY
}

// IsPrimary 是否为主显示器。
func (this *Monitor) IsPrimary() bool {
	return this != nil && this.primary
}

// GetMonitors 返回当前已连接显示器快照。
func GetMonitors() []*Monitor {
	return platformGetMonitors()
}

// GetPrimaryMonitor 返回主显示器；无则取列表第一个。
func GetPrimaryMonitor() *Monitor {
	mons := platformGetMonitors()
	for _, m := range mons {
		if m != nil && m.primary {
			return m
		}
	}
	if len(mons) > 0 {
		return mons[0]
	}
	return nil
}
