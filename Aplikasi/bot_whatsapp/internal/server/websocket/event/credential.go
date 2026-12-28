package websocket_event

func NewCredentialNotValid() *WsFromApplicationEvent {
	return &WsFromApplicationEvent{
		Event:   CredentialNotValid,
		Payload: nil,
	}
}
