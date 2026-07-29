package events

// 事件类型字符串约定：camelCase；常量名 UPPER_SNAKE。
// 覆盖 window / network / apu / gpu / database / format / 桌面能力等域；
// 业务包按需派发，常量预留以保证监听侧类型稳定。

const (
	// —— 生命周期 / 通用 ——
	ADDED    = "added"
	REMOVED  = "removed"
	INIT     = "init"
	READY    = "ready"
	OPEN     = "open"
	CLOSE    = "close"
	CLOSING  = "closing"
	START    = "start"
	STOP     = "stop"
	PAUSE    = "pause"
	RESUME   = "resume"
	COMPLETE = "complete"
	CANCEL   = "cancel"
	ABORT    = "abort"
	EXIT     = "exit"
	UNLOAD   = "unload"
	DESTROY  = "destroy"
	ERROR    = "error"
	IO_ERROR = "ioError"
	TIMEOUT  = "timeout"
	PROGRESS = "progress"
	WARNING  = "warning"
	RETRY    = "retry"
	FAIL     = "fail"
	SUCCESS  = "success"

	// —— 状态变更（通用；apu.AudioContext / 连接态等均可复用）——
	STATE_CHANGE = "stateChange"

	// —— 通用 UI ——
	CHANGE       = "change"
	VALUE_CHANGE = "valueChange"
	CLEAR        = "clear"
	SELECT       = "select"
	INPUT        = "input"
	SUBMIT       = "submit"
	SHOW         = "show"
	HIDE         = "hide"
	ENABLE       = "enable"
	DISABLE      = "disable"
	SCROLL       = "scroll"
	RESIZE       = "resize"
	FULLSCREEN   = "fullscreen"

	// —— 帧循环 / 应用态 ——
	ENTER_FRAME    = "enterFrame"
	EXIT_FRAME     = "exitFrame"
	UPDATE         = "update"
	FIXED_UPDATE   = "fixedUpdate"
	RENDER         = "render"
	APP_PAUSE      = "appPause"
	APP_RESUME     = "appResume"
	MEMORY_WARNING = "memoryWarning"

	// —— 网络 / IO ——
	CONNECT           = "connect"
	DISCONNECT        = "disconnect"
	RECONNECT         = "reconnect"
	RECONNECT_FAIL    = "reconnectFail"
	MESSAGE           = "message"
	HEARTBEAT         = "heartbeat"
	SEND              = "send"
	RECEIVE           = "receive"
	UPLOADING         = "uploading"
	UPLOAD_FAIL       = "uploadFail"
	UPLOAD_COMPLETE   = "uploadComplete"
	DOWNLOADING       = "downloading"
	DOWNLOAD_FAIL     = "downloadFail"
	DOWNLOAD_COMPLETE = "downloadComplete"

	// —— 指针（统一鼠键 / 触控 / 笔）——
	POINTER_DOWN   = "pointerDown"
	POINTER_UP     = "pointerUp"
	POINTER_MOVE   = "pointerMove"
	POINTER_CANCEL = "pointerCancel"
	POINTER_ENTER  = "pointerEnter"
	POINTER_LEAVE  = "pointerLeave"
	CONTEXT_MENU   = "contextMenu"

	// —— 鼠标 ——
	CLICK             = "click"
	DOUBLE_CLICK      = "doubleClick"
	MIDDLE_CLICK      = "middleClick"
	MIDDLE_MOUSE_DOWN = "middleMouseDown"
	MIDDLE_MOUSE_UP   = "middleMouseUp"
	MOUSE_DOWN        = "mouseDown"
	MOUSE_UP          = "mouseUp"
	MOUSE_MOVE        = "mouseMove"
	MOUSE_WHEEL       = "mouseWheel"
	RIGHT_CLICK       = "rightClick"
	RIGHT_MOUSE_DOWN  = "rightMouseDown"
	RIGHT_MOUSE_UP    = "rightMouseUp"
	ROLL_OUT          = "rollOut"
	ROLL_OVER         = "rollOver"
	HOVER             = "hover"
	LEAVE             = "leave"

	// —— 触控 ——
	TOUCH_START  = "touchStart"
	TOUCH_MOVE   = "touchMove"
	TOUCH_END    = "touchEnd"
	TOUCH_CANCEL = "touchCancel"

	// —— 手势（合成）——
	GESTURE_PINCH      = "gesturePinch"
	GESTURE_ROTATE     = "gestureRotate"
	GESTURE_PAN        = "gesturePan"
	GESTURE_SWIPE      = "gestureSwipe"
	GESTURE_LONG_PRESS = "gestureLongPress"

	// —— UI 拖拽 ——
	DRAG_START = "dragStart"
	DRAG       = "drag"
	DRAG_END   = "dragEnd"

	// —— 键盘 / 文本 / IME ——
	KEY_DOWN   = "keyDown"
	KEY_UP     = "keyUp"
	KEY_PRESS  = "keyPress"
	KEY_REPEAT = "keyRepeat"
	TEXT_INPUT = "textInput"
	CHAR_MODS  = "charMods"
	IME_START  = "imeStart"
	IME_UPDATE = "imeUpdate"
	IME_END    = "imeEnd"

	// —— 焦点 ——
	FOCUS_IN  = "focusIn"
	FOCUS_OUT = "focusOut"

	// —— 窗口 / 显示 ——
	WINDOW_REFRESH       = "windowRefresh"
	WINDOW_MOVE          = "windowMove"
	WINDOW_RESIZE        = "windowResize"
	WINDOW_REDRAW        = "windowRedraw"
	WINDOW_CLOSE         = "windowClose"
	WINDOW_ICONIFY       = "windowIconify"
	WINDOW_RESTORE       = "windowRestore"
	WINDOW_MAXIMIZE      = "windowMaximize"
	WINDOW_FOCUS         = "windowFocus"
	WINDOW_BLUR          = "windowBlur"
	WINDOW_CLOSE_REQUEST = "windowCloseRequest"
	WINDOW_SHOW          = "windowShow"
	WINDOW_HIDE          = "windowHide"
	FRAMEBUFFER_RESIZE   = "framebufferResize"
	CONTENT_SCALE_CHANGE = "contentScaleChange"
	DPI_CHANGE           = "dpiChange"
	CURSOR_ENTER         = "cursorEnter"
	CURSOR_LEAVE         = "cursorLeave"
	CURSOR_CHANGE        = "cursorChange"
	DISPLAY_CONNECT      = "displayConnect"
	DISPLAY_DISCONNECT   = "displayDisconnect"
	DISPLAY_CHANGE       = "displayChange"

	// —— 剪贴板 / 文件拖放 ——
	COPY       = "copy"
	CUT        = "cut"
	PASTE      = "paste"
	DROP       = "drop"
	DRAG_ENTER = "dragEnter"
	DRAG_OVER  = "dragOver"
	DRAG_LEAVE = "dragLeave"

	// —— 手柄 ——
	GAMEPAD_CONNECTED    = "gamepadConnected"
	GAMEPAD_DISCONNECTED = "gamepadDisconnected"
	GAMEPAD_BUTTON       = "gamepadButton"
	GAMEPAD_AXIS         = "gamepadAxis"

	// —— 传感器 ——
	DEVICE_ORIENTATION = "deviceOrientation"
	DEVICE_MOTION      = "deviceMotion"

	// —— 音频（apu / Web Audio 风格）——
	ENDED         = "ended"        // BufferSource / Oscillator 播放结束
	AUDIO_PROCESS = "audioProcess" // 自定义处理回调帧
	UNDERRUN      = "underrun"     // 输出欠载
	OVERRUN       = "overrun"      // 采集过载
	MUTE          = "mute"
	UNMUTE        = "unmute"
	VOLUME_CHANGE = "volumeChange"
	DEVICE_CHANGE = "deviceChange" // 音频输出设备插拔 / 切换

	// —— GPU（webgpu Device / Queue）——
	DEVICE_LOST      = "deviceLost"
	UNCAPTURED_ERROR = "uncapturedError"
	VALIDATION_ERROR = "validationError"
	OUT_OF_MEMORY    = "outOfMemory"
	INTERNAL_ERROR   = "internalError"
	WORK_DONE        = "workDone" // Queue.OnSubmittedWorkDone
	ADAPTER_CHANGE   = "adapterChange"
	PIPELINE_ERROR   = "pipelineError"

	// —— 数据库（SQL / KV）——
	QUERY_START          = "queryStart"
	QUERY_COMPLETE       = "queryComplete"
	QUERY_ERROR          = "queryError"
	TRANSACTION_START    = "transactionStart"
	TRANSACTION_COMMIT   = "transactionCommit"
	TRANSACTION_ROLLBACK = "transactionRollback"
	MIGRATE_START        = "migrateStart"
	MIGRATE_PROGRESS     = "migrateProgress"
	MIGRATE_COMPLETE     = "migrateComplete"
	MIGRATE_FAIL         = "migrateFail"
	CACHE_HIT            = "cacheHit"
	CACHE_MISS           = "cacheMiss"
	CACHE_EVICT          = "cacheEvict"

	// —— 媒体编解码（format/audio · format/image）——
	DECODE_START    = "decodeStart"
	DECODE_PROGRESS = "decodeProgress"
	DECODE_COMPLETE = "decodeComplete"
	DECODE_ERROR    = "decodeError"
	ENCODE_START    = "encodeStart"
	ENCODE_PROGRESS = "encodeProgress"
	ENCODE_COMPLETE = "encodeComplete"
	ENCODE_ERROR    = "encodeError"
)
