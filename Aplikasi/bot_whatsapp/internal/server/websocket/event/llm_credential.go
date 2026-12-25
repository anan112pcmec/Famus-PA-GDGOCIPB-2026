package websocket_event

const (
	Verified   string = "VERIFIED"
	UnVerified string = "UNVERIFIED"
)

var LlmCredentialEnums map[string]bool = map[string]bool{
	Verified:   true,
	UnVerified: true,
}

func ValidateLlmCredentialEnums(p string) bool {
	return LlmCredentialEnums[p]
}

func NewLlmCredentialEvents(S string) *WsFromApplicationEvent {
	if !ValidateLlmCredentialEnums(S) {
		return nil
	}

	return NewWsFromApplicationEvent(LlmCredential, S)
}
