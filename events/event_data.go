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

// ErrorEventData 通用错误事件数据。
type ErrorEventData struct {
	Code    int
	Message string
	Cause   error
	Op      string
}

// StateChangeEventData 通用状态变更。
type StateChangeEventData struct {
	From string
	To   string
}

// NetworkMessageEventData 网络消息。
type NetworkMessageEventData struct {
	Data     []byte
	Binary   bool
	Remote   string
	Sequence uint64
}

// HeartbeatEventData 心跳往返。
type HeartbeatEventData struct {
	SentAt     int64
	ReceivedAt int64
	RTT        float64 // 秒；未知时为 0
	Outbound   bool
}

// AudioEndedEventData 音频节点播放结束。
type AudioEndedEventData struct {
	NodeType string
	When     float64
}

// AudioProcessEventData 音频处理帧。
type AudioProcessEventData struct {
	InputChannels  int
	OutputChannels int
	FrameCount     int
	SampleRate     float64
	CurrentTime    float64
}

// AudioDeviceEventData 音频设备变更。
type AudioDeviceEventData struct {
	Name       string
	SampleRate int
	Channels   int
	Default    bool
	Connected  bool
}

// VolumeChangeEventData 音量 / 增益变更。
type VolumeChangeEventData struct {
	Value float64
	Muted bool
}

// DeviceLostEventData GPU 设备丢失。
type DeviceLostEventData struct {
	Reason  string
	Message string
}

// GPUErrorEventData GPU 未捕获 / 校验 / OOM 等错误。
type GPUErrorEventData struct {
	Kind    string // validation | out-of-memory | internal | uncaptured
	Message string
}

// WorkDoneEventData 队列提交完成。
type WorkDoneEventData struct {
	Label string
}

// DatabaseEventData SQL / KV 操作事件。
type DatabaseEventData struct {
	Driver  string
	Op      string
	SQL     string
	Key     string
	Rows    int64
	Elapsed float64 // 秒
	Error   string
}

// MigrateEventData 迁移进度。
type MigrateEventData struct {
	From    int
	To      int
	Current int
	Name    string
	Percent float64
}

// CacheEventData 缓存命中 / 淘汰。
type CacheEventData struct {
	Key    string
	Size   int64
	Hits   int64
	Misses int64
}

// MediaCodecEventData 编解码进度 / 完成。
type MediaCodecEventData struct {
	Format   string // wav / png / …
	Kind     string // audio | image
	BytesIn  int64
	BytesOut int64
	Percent  float64
	Width    int
	Height   int
	Duration float64 // 音频时长（秒）；图像为 0
	Error    string
}

// CursorChangeEventData 光标形状 / 模式变更。
type CursorChangeEventData struct {
	Shape string
	Mode  string
}
