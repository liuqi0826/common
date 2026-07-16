package events

// PointerKind 指针设备种类。
type PointerKind int

const (
	PointerKindMouse PointerKind = iota
	PointerKindTouch
	PointerKindPen
)

// MouseEventData 鼠标事件数据。
type MouseEventData struct {
	X                int
	Y                int
	MovementX        int
	MovementY        int
	StageX           int
	StageY           int
	Button           int
	Buttons          int
	DeltaX           float64
	DeltaY           float64
	Delta            int // 兼容滚轮纵向步数；优先使用 DeltaY
	AltKey           bool
	CtrlKey          bool
	ShiftKey         bool
	MetaKey          bool
	LeftButtonDown   bool
	RightButtonDown  bool
	MiddleButtonDown bool
}

// PointerEventData 统一指针事件数据（鼠标 / 触控 / 笔）。
type PointerEventData struct {
	PointerID int
	Kind      PointerKind
	X         int
	Y         int
	MovementX int
	MovementY int
	StageX    int
	StageY    int
	Pressure  float64
	TiltX     float64
	TiltY     float64
	Twist     float64
	Button    int
	Buttons   int
	AltKey    bool
	CtrlKey   bool
	ShiftKey  bool
	MetaKey   bool
	IsPrimary bool
}

// TouchPoint 单点触控。
type TouchPoint struct {
	ID     int
	X      int
	Y      int
	Force  float64
	Radius float64
}

// TouchEventData 多点触控事件数据。
type TouchEventData struct {
	Touches        []TouchPoint
	ChangedTouches []TouchPoint
	AltKey         bool
	CtrlKey        bool
	ShiftKey       bool
	MetaKey        bool
}

// GestureEventData 合成手势事件数据。
type GestureEventData struct {
	Scale        float64
	Rotation     float64
	TranslationX float64
	TranslationY float64
	VelocityX    float64
	VelocityY    float64
	CenterX      int
	CenterY      int
}

// DragEventData UI 或文件拖拽过程数据。
type DragEventData struct {
	X         int
	Y         int
	StageX    int
	StageY    int
	DeltaX    int
	DeltaY    int
	Paths     []string
	MimeTypes []string
	Payload   any
}

// KeyboardEventData 键盘事件数据。
type KeyboardEventData struct {
	CharCode    int
	KeyCode     int
	KeyLocation int
	ScanCode    int
	Key         string
	Code        string
	Repeat      bool
	AltKey      bool
	CtrlKey     bool
	ShiftKey    bool
	MetaKey     bool
}

// TextInputEventData 已提交文本输入。
type TextInputEventData struct {
	Text string
}

// IMECompositionEventData IME 组合事件数据。
type IMECompositionEventData struct {
	Text        string
	Start       int
	End         int
	IsComposing bool
}

// CharModsEventData 字符与修饰键事件数据。
type CharModsEventData struct {
	CharCode int
	Mods     int
	AltKey   bool
	CtrlKey  bool
	ShiftKey bool
	MetaKey  bool
}

// WindowEventData 窗口事件数据。
type WindowEventData struct {
	WindowTitle     string
	WindowWidth     int
	WindowHeight    int
	WindowPositionX int
	WindowPositionY int
	Resizable       bool
	MonitorIndex    int
}

// WindowFocusEventData 窗口焦点事件数据。
type WindowFocusEventData struct {
	Focused bool
}

// WindowIconifyEventData 窗口最小化 / 恢复事件数据。
type WindowIconifyEventData struct {
	Iconified bool
}

// WindowMaximizeEventData 窗口最大化事件数据。
type WindowMaximizeEventData struct {
	Maximized bool
}

// WindowCloseRequestEventData 可取消的关闭请求。
type WindowCloseRequestEventData struct {
	Cancel bool
}

// FramebufferSizeEventData 帧缓冲尺寸事件数据。
type FramebufferSizeEventData struct {
	Width  int
	Height int
}

// ContentScaleEventData 内容缩放 / DPI 事件数据。
type ContentScaleEventData struct {
	ScaleX float32
	ScaleY float32
	DPI    float32
}

// CursorEnterEventData 光标进入/离开事件数据。
type CursorEnterEventData struct {
	Entered bool
}

// DisplayEventData 显示器插拔事件数据。
type DisplayEventData struct {
	MonitorIndex int
	Name         string
	Width        int
	Height       int
	ScaleX       float32
	ScaleY       float32
}

// DropEventData 文件拖放落地事件数据。
type DropEventData struct {
	X     int
	Y     int
	Paths []string
}

// ClipboardEventData 剪贴板事件数据。
type ClipboardEventData struct {
	Mime string
	Text string
	Data []byte
}

// ProgressEventData 进度事件数据。
type ProgressEventData struct {
	Loaded  int64
	Total   int64
	Percent float64
	Label   string
}

// FrameEventData 帧循环事件数据。
type FrameEventData struct {
	Time       float64
	Delta      float64
	FrameIndex uint64
}

// GamepadEventData 手柄事件数据。
type GamepadEventData struct {
	Index     int
	Name      string
	Button    int
	Axis      int
	Value     float64
	Pressed   bool
	Connected bool
}

// OrientationEventData 设备朝向。
type OrientationEventData struct {
	Alpha    float64
	Beta     float64
	Gamma    float64
	Absolute bool
}

// MotionEventData 设备运动。
type MotionEventData struct {
	AccelX        float64
	AccelY        float64
	AccelZ        float64
	AccelGravityX float64
	AccelGravityY float64
	AccelGravityZ float64
	RotationAlpha float64
	RotationBeta  float64
	RotationGamma float64
	Interval      float64
}
