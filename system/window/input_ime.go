package window

import "github.com/liuqi0826/common/events"

func (this *Window) onIME(action IMEAction, text string, start, end int) {
	this.mu.Lock()
	switch action {
	case IMEStart:
		this.imeText = text
	case IMEUpdate:
		this.imeText = text
	case IMEEnd:
		this.imeText = ""
	}
	composing := action != IMEEnd
	data := &events.IMECompositionEventData{
		Text:        text,
		Start:       start,
		End:         end,
		IsComposing: composing,
	}
	var typ string
	switch action {
	case IMEStart:
		typ = events.IME_START
	case IMEUpdate:
		typ = events.IME_UPDATE
	default:
		typ = events.IME_END
	}
	this.mu.Unlock()
	this.emit(typ, data)
}
