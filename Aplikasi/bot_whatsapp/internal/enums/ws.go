// Package enums = enum pesan WebSocket (web-dashboard <-> bot) dan status sesi.
package enums

type UserAction int // WsFromUserRequest

const (
	ActionHandshake   UserAction = 1
	ActionPairing     UserAction = 2
	ActionCheckStatus UserAction = 3
	ActionUnpairing   UserAction = 4
	ActionSendMessage UserAction = 5
)

type AppEvent int // WsFromApplicationRequest

const (
	EventCodePairing   AppEvent = 1
	EventSessionStatus AppEvent = 2
	EventUnpaired      AppEvent = 3
	EventLLMCredential AppEvent = 4
	EventNRT           AppEvent = 5
	EventSendFailed    AppEvent = 6 // gagal kirim pesan seketika (Realtime_Unsafe)
	EventSendResult    AppEvent = 7 // tambahan: ack SEND_MESSAGE
)

// bot_sessions.status
const (
	SessionPairing  = "PAIRING"
	SessionPaired   = "PAIRED"
	SessionCanceled = "CANCELED"
	SessionUnpaired = "UNPAIRED"
)
