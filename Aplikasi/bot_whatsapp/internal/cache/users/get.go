package users_cache

import (
	"github.com/gofiber/contrib/websocket"

	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	cpy := *p
	return &cpy
}

// cloneMap menyalin map beserta struct di dalamnya.
func cloneMap[K comparable, V any](m map[K]*V) map[K]*V {
	if m == nil {
		return nil
	}
	cpy := make(map[K]*V, len(m))
	for k, v := range m {
		cpy[k] = clonePtr(v)
	}
	return cpy
}

func (u *UserData) GetSettings() *pg_models.UserSettings {
	if u == nil {
		return nil
	}
	u.Mutex.RLock()
	defer u.Mutex.RUnlock()
	return clonePtr(u.Settings)
}

func (u *UserData) GetConstraintPrompt() *pg_models.UserConstraintPrompt {
	if u == nil {
		return nil
	}
	u.Mutex.RLock()
	defer u.Mutex.RUnlock()
	return clonePtr(u.ConstraintPrompt)
}

func (u *UserData) GetChatEntities() map[string]*pg_models.ChatEntities {
	if u == nil {
		return nil
	}
	u.Mutex.RLock()
	defer u.Mutex.RUnlock()
	return cloneMap(u.ChatEntities)
}

func (u *UserData) GetScheduledChats() map[string]*pg_models.ScheduledChat {
	if u == nil {
		return nil
	}
	u.Mutex.RLock()
	defer u.Mutex.RUnlock()
	return cloneMap(u.ScheduledChats)
}

func (u *UserData) GetAICredential() *pg_models.UserAICredential[string] {
	if u == nil {
		return nil
	}
	u.Mutex.RLock()
	defer u.Mutex.RUnlock()
	return clonePtr(u.AICredential)
}

func (u *UserData) GetModelPreference() *pg_models.UserModelPreference {
	if u == nil {
		return nil
	}
	u.Mutex.RLock()
	defer u.Mutex.RUnlock()
	return clonePtr(u.ModelPreference)
}

func (u *UserData) GetPrivacyExclusions() map[string]*pg_models.PrivacyRelationExclusion {
	if u == nil {
		return nil
	}
	u.Mutex.RLock()
	defer u.Mutex.RUnlock()
	return cloneMap(u.PrivacyExclusions)
}

func (u *UserData) GetWebSocketConnection() *websocket.Conn {
	if u == nil {
		return nil
	}

	u.Mutex.RLock()
	defer u.Mutex.RUnlock()
	return u.Websocket
}

func (u *UserData) PassSendMessageChannel() <-chan *pg_models.ScheduledChat {
	if u == nil {
		return nil
	}

	u.Mutex.RLock()
	defer u.Mutex.RUnlock()

	return u.SendMessage
}

func (u *UserData) PassNewScheduledChatChannel() <-chan string {
	if u == nil {
		return nil
	}

	u.Mutex.RLock()
	defer u.Mutex.RUnlock()

	return u.NewScheduledChats
}

func (u *UserData) PassNewPhoneNumberChangedChannel() <-chan string {
	if u == nil {
		return nil
	}

	u.Mutex.RLock()
	defer u.Mutex.RUnlock()

	return u.PhoneNumberChanged
}
