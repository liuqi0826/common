package events

type Event struct {
	Type   string
	Target any
	Data   any

	host IEventDispatcher
}

func (this *Event) GetHost() IEventDispatcher {
	return this.host
}
