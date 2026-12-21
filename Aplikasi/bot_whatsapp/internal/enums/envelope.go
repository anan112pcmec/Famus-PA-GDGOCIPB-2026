package enums

import "encoding/json"

type WsFromUserRequest struct {
	Action  UserAction      `json:"action"`
	Payload json.RawMessage `json:"payload"`
}

type WsFromApplicationRequest struct {
	Event   AppEvent `json:"event"`
	Payload any      `json:"payload"`
}

// Error = format error yang sama untuk HTTP dan WebSocket.
type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"error"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func NewError(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}
