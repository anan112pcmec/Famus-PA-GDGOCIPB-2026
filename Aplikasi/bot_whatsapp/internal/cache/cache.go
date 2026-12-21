// Package cache = cache in-memory per user_id, semua akses lewat mutex.
package cache

import (
	"encoding/json"
	"sync"

	pg "Murot-pa/bot-whatsapp/internal/models/pg"
)

// Conn = koneksi websocket dashboard milik user.
type Conn interface {
	Send(v any) error
	Close() error
}

type UserData struct {
	Users             pg.Users
	Settings          pg.UserSettings
	ConstraintPrompt  pg.UserConstraintPrompt
	ChatEntities      map[string]pg.ChatEntities
	ScheduledChats    map[string]pg.ScheduledChat
	AICredential      pg.UserAICredential
	PrivacyExclusions map[int64]pg.PrivacyRelationExclusion
	Websocket         Conn
}

type Store struct {
	mu    sync.RWMutex
	users map[string]*UserData
}

func New() *Store { return &Store{users: map[string]*UserData{}} }

func newUserData() *UserData {
	return &UserData{
		ChatEntities:      map[string]pg.ChatEntities{},
		ScheduledChats:    map[string]pg.ScheduledChat{},
		PrivacyExclusions: map[int64]pg.PrivacyRelationExclusion{},
	}
}

// Write menjalankan fn dengan lock tulis. Entri dibuat kalau belum ada.
// Jangan simpan pointer *UserData di luar fn.
func (s *Store) Write(userID string, fn func(*UserData)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.users[userID]
	if !ok {
		d = newUserData()
		s.users[userID] = d
	}
	fn(d)
}

// Read menjalankan fn dengan lock baca. false kalau user tidak ada di cache.
func (s *Store) Read(userID string, fn func(*UserData)) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.users[userID]
	if ok {
		fn(d)
	}
	return ok
}

// ClearBotData membuang data bot, koneksi websocket dipertahankan.
func (s *Store) ClearBotData(userID string) {
	s.Write(userID, func(d *UserData) {
		ws := d.Websocket
		*d = *newUserData()
		d.Websocket = ws
	})
}

// BindConn mengikat koneksi baru; koneksi lama (kalau ada) dikembalikan.
func (s *Store) BindConn(userID string, c Conn) (old Conn) {
	s.Write(userID, func(d *UserData) { old, d.Websocket = d.Websocket, c })
	return old
}

// UnbindConn melepas koneksi hanya kalau masih koneksi yang sama.
func (s *Store) UnbindConn(userID string, c Conn) {
	s.Write(userID, func(d *UserData) {
		if d.Websocket == c {
			d.Websocket = nil
		}
	})
}

// Conn mengembalikan koneksi websocket user (bisa nil).
func (s *Store) Conn(userID string) (c Conn) {
	s.Read(userID, func(d *UserData) { c = d.Websocket })
	return c
}

// Patch mengembalikan salinan current yang ditimpa field yang ada di JSON patch.
// Salinan dibuat dulu supaya pointer lama tidak ikut berubah (hindari data race).
func Patch[T any](current T, patch []byte) (T, error) {
	var next T
	raw, err := json.Marshal(current)
	if err != nil {
		return current, err
	}
	if err := json.Unmarshal(raw, &next); err != nil {
		return current, err
	}
	if err := json.Unmarshal(patch, &next); err != nil {
		return current, err
	}
	return next, nil
}
