package websocket_event

type WsFromApplicationEvent struct {
	Event   string `json:"event"`
	Payload any    `json:"payload"`
}

func NewWsFromApplicationEvent(E string, P any) *WsFromApplicationEvent {
	if !ValidateFromWsEventEnums(E) {
		return nil
	}

	return &WsFromApplicationEvent{
		Event:   E,
		Payload: P,
	}
}
