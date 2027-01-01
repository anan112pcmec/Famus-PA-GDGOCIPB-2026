package websocket_event

import (
	ms_models "Murot-pa/bot-whatsapp/internal/storage/meilisearch/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

const (
	NewMessages     string = "NEW_MESSAGES"
	EditMessages    string = "EDIT_MESSAGES"
	NewChatEntities string = "NEW_CHAT_ENTITIES"
	NewTransaction  string = "NEW_TRANSACTION"
	NewBotSessions  string = "NEW_BOT_SESSIONS"
	EditBotSessions string = "EDIT_BOT_SESSIONS"
)

var NotificationRealtimeEnums = map[string]bool{
	NewMessages:     true,
	EditMessages:    true,
	NewChatEntities: true,
	NewTransaction:  true,
	NewBotSessions:  true,
	EditBotSessions: true,
}

type RealtimePayloadData interface {
	*ms_models.Message | *pg_models.Transaction | *pg_models.BotSession | *pg_models.ChatEntities
}

type NotificationRealtimePayload[T RealtimePayloadData] struct {
	Type    string `json:"type"`
	Payload T      `json:"payload"`
}

func NewNotificationingRealtimeEvents[T RealtimePayloadData](t string, d T) *WsFromApplicationEvent {
	return NewWsFromApplicationEvent(NotificationRealtime, NotificationRealtimePayload[T]{
		Type:    t,
		Payload: d,
	})
}
