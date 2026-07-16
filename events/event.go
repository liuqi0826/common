package events

type Event struct {
	Type   string
	Target any
	Data   any

	host IEventDispatcher
}

// CreateEvent 创建事件；Target / host 由 DispatchEvent 填充。
func CreateEvent(typ string, data any) *Event {
	return &Event{Type: typ, Data: data}
}

func (this *Event) GetHost() IEventDispatcher {
	return this.host
}
