package events

// 事件类型字符串约定：camelCase；常量名 UPPER_SNAKE。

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
	EXIT     = "exit"
	UNLOAD   = "unload"
	DESTROY  = "destroy"
	ERROR    = "error"
	IO_ERROR = "ioError"
	TIMEOUT  = "timeout"
	PROGRESS = "progress"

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
	CONNECT         = "connect"
	DISCONNECT      = "disconnect"
	RECONNECT       = "reconnect"
	MESSAGE         = "message"
	UPLOADING       = "uploading"
	UPLOAD_FAIL     = "uploadFail"
	UPLOAD_COMPLETE = "uploadComplete"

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
	GESTURE_PINCH  = "gesturePinch"
	GESTURE_ROTATE = "gestureRotate"
	GESTURE_PAN    = "gesturePan"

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
	WINDOW_ICONIFY       = "windowIconify"
	WINDOW_RESTORE       = "windowRestore"
	WINDOW_MAXIMIZE      = "windowMaximize"
	WINDOW_FOCUS         = "windowFocus"
	WINDOW_BLUR          = "windowBlur"
	WINDOW_CLOSE_REQUEST = "windowCloseRequest"
	FRAMEBUFFER_RESIZE   = "framebufferResize"
	CONTENT_SCALE_CHANGE = "contentScaleChange"
	DPI_CHANGE           = "dpiChange"
	CURSOR_ENTER         = "cursorEnter"
	CURSOR_LEAVE         = "cursorLeave"
	DISPLAY_CONNECT      = "displayConnect"
	DISPLAY_DISCONNECT   = "displayDisconnect"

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
)
