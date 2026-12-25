package websocket_event

import "strings"

type PairingInformationPayload struct {
	Status string `json:"status"`
	Code   string `json:"code"`
}

const (
	Pairing   string = "PAIRING"
	Code      string = "CODE"
	Paired    string = "PAIRED"
	Unpairing string = "UNPAIRING"
	Unpaired  string = "UNPAIRED"
)

var PairingEnums map[string]bool = map[string]bool{
	Pairing:   true,
	Code:      true,
	Paired:    true,
	Unpairing: true,
	Unpaired:  true,
}

func ValidatePairingEnums(p string) bool {
	return PairingEnums[p]
}

func NewPairingEvent(S string, C *string) *WsFromApplicationEvent {
	if !ValidatePairingEnums(S) {
		return nil
	}
	var code string = ""
	if C != nil && strings.TrimSpace(*C) != "" {
		code = *C
	}

	p := PairingInformationPayload{
		Status: S,
		Code:   code,
	}

	return NewWsFromApplicationEvent(PairingInformation, p)
}
