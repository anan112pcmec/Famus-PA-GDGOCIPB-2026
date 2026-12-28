package websocket_event

const (
	Connected    string = "CONNECTED"
	NotConnected string = "NOT_CONNECTED"
)

var SessionStatusEnums map[string]bool = map[string]bool{
	Connected:    true,
	NotConnected: true,
}

func ValidateSessionStatusEnums(p string) bool {
	return SessionStatusEnums[p]
}

func NewValidateSessionStatusEvent(S string) *WsFromApplicationEvent {
	if !ValidateSessionStatusEnums(S) {
		return nil
	}

	return NewWsFromApplicationEvent(SessionStatus, S)
}
