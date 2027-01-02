package websocket_event

const (
	PairingInformation   string = "PAIRING_INFORMATION"
	SessionStatus        string = "SESSION_STATUS"
	LlmCredential        string = "LLM_CREDENTIAL"
	SendMessageStatus    string = "SEND_MESSAGE_STATUS"
	CredentialNotValid   string = "CREDENTIAL_NOT_VALID"
	NotificationRealtime string = "NOTIFICATION_REALTIME"
)

var FromWsEventEnums map[string]bool = map[string]bool{
	PairingInformation:   true,
	SessionStatus:        true,
	LlmCredential:        true,
	SendMessageStatus:    true,
	CredentialNotValid:   true,
	NotificationRealtime: true,
}

func ValidateFromWsEventEnums(p string) bool {
	return FromWsEventEnums[p]
}
