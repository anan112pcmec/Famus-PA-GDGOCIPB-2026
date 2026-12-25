package websocket_event

type ModelSendMessageStatus struct {
	Id     int64  `json:"id"`
	Status string `json:"status"`
}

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

func NewSendMessageStatusEvent(S string, i int64) *WsFromApplicationEvent {
	if !ValidateSendMessageStatusEnums(S) {
		return nil
	}

	return NewWsFromApplicationEvent(SendMessageStatus, ModelSendMessageStatus{Id: i, Status: S})
}
