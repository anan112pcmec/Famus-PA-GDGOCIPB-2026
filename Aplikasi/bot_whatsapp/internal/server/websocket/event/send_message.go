package websocket_event

const (
	Success string = "SUCCESS"
	Failed  string = "FAILED"
)

var SendMessageStatusEnums map[string]bool = map[string]bool{
	Success: true,
	Failed:  true,
}

func ValidateSendMessageStatusEnums(p string) bool {
	return SendMessageStatusEnums[p]
}

func NewSendMessageStatusEvent(S string) *WsFromApplicationEvent {
	if !ValidateSendMessageStatusEnums(S) {
		return nil
	}

	return NewWsFromApplicationEvent(SendMessageStatus, S)
}
