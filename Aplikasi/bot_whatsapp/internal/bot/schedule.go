package bot

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"Murot-pa/bot-whatsapp/internal/cache"
	pg "Murot-pa/bot-whatsapp/internal/models/pg"
)

// scheduler = goroutine penjadwalan: satu timer per scheduled chat hari ini,
// plus pemicu reset harian 00:00 WIB.
type scheduler struct {
	b       *Bot
	mu      sync.Mutex
	timers  map[string]*time.Timer
	started bool
	stopFn  context.CancelFunc
}

func newScheduler(b *Bot) *scheduler { return &scheduler{b: b, timers: map[string]*time.Timer{}} }

// start dipanggil sekali setelah bot aktif / dipulihkan.
func (s *scheduler) start() {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return
	}
	s.started = true
	ctx, cancel := context.WithCancel(s.b.ctx)
	s.stopFn = cancel
	s.mu.Unlock()
	go s.daily(ctx)
}

func (s *scheduler) stop() {
	s.mu.Lock()
	if s.stopFn != nil {
		s.stopFn()
	}
	s.mu.Unlock()
	s.reset()
}

func (s *scheduler) reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, t := range s.timers {
		t.Stop()
		delete(s.timers, id)
	}
}

func (s *scheduler) remove(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.timers[id]; ok {
		t.Stop()
		delete(s.timers, id)
	}
}

var dayNames = [7][]string{
	{"minggu", "sunday"}, {"senin", "monday"}, {"selasa", "tuesday"}, {"rabu", "wednesday"},
	{"kamis", "thursday"}, {"jumat", "jum'at", "friday"}, {"sabtu", "saturday"},
}

func hasDay(hari []string, d time.Weekday) bool {
	for _, h := range hari {
		for _, n := range dayNames[d] {
			if strings.EqualFold(strings.TrimSpace(h), n) {
				return true
			}
		}
	}
	return false
}

// fireAt: kapan jadwal ini jalan. Hari diisi = berulang tiap hari itu (jam dari ScheduledAt, WIB);
// Hari kosong = sekali pada ScheduledAt. false kalau hari ini tidak berlaku atau sudah lewat.
func fireAt(sc pg.ScheduledChat, now time.Time) (time.Time, bool) {
	if sc.ScheduledAt == nil {
		return time.Time{}, false
	}
	at, n := sc.ScheduledAt.In(wib), now.In(wib)
	t := at
	if sc.Hari != nil && len(*sc.Hari) > 0 {
		if !hasDay(*sc.Hari, n.Weekday()) {
			return time.Time{}, false
		}
		t = time.Date(n.Year(), n.Month(), n.Day(), at.Hour(), at.Minute(), at.Second(), 0, wib)
	}
	return t, t.After(n)
}

// upsert memasang (ulang) timer untuk satu jadwal.
func (s *scheduler) upsert(sc pg.ScheduledChat) {
	id := sc.ID.String()
	s.remove(id)
	now := time.Now()
	t, ok := fireAt(sc, now)
	if !ok {
		return
	}
	s.mu.Lock()
	s.timers[id] = time.AfterFunc(t.Sub(now), func() { s.fire(id) })
	s.mu.Unlock()
}

func (s *scheduler) fire(id string) {
	s.mu.Lock()
	delete(s.timers, id)
	s.mu.Unlock()

	var sc pg.ScheduledChat
	var ok bool
	s.b.m.Cache.Write(s.b.userID, func(d *cache.UserData) {
		if sc, ok = d.ScheduledChats[id]; ok {
			delete(d.ScheduledChats, id) // sudah terkirim
		}
	})
	if !ok || str(sc.TargetJID) == "" || str(sc.MessageText) == "" {
		return // dihapus / tidak valid
	}
	ctx, cancel := context.WithTimeout(s.b.ctx, 30*time.Second)
	defer cancel()
	if _, err := s.b.sendText(ctx, str(sc.TargetJID), str(sc.MessageText)); err != nil {
		log.Printf("scheduled chat %s: %v", id, err) // target tidak valid / sesi tidak aktif: abaikan
	}
}

// daily: ambil jadwal hari ini, lalu reset tiap 00:00 WIB.
func (s *scheduler) daily(ctx context.Context) {
	s.load(ctx, false)
	for {
		n := time.Now().In(wib)
		next := time.Date(n.Year(), n.Month(), n.Day()+1, 0, 0, 0, 0, wib)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
		}
		s.reset()
		s.b.m.Cache.Write(s.b.userID, func(d *cache.UserData) { d.ScheduledChats = map[string]pg.ScheduledChat{} })
		s.load(ctx, true)
	}
}

// load = flow Mengambil Data Scheduled Chat. retry=true hanya untuk pergantian hari.
func (s *scheduler) load(ctx context.Context, retry bool) {
	b := s.b
	for {
		list, err := b.m.Core.ScheduledToday(ctx, b.userID)
		if err == nil {
			ids := make([]string, 0, len(list))
			b.m.Cache.Write(b.userID, func(d *cache.UserData) {
				for _, sc := range list {
					d.ScheduledChats[sc.ID.String()] = sc
				}
			})
			for _, sc := range list {
				ids = append(ids, sc.ID.String())
				s.upsert(sc)
			}
			if len(ids) > 0 {
				if err := b.m.Core.MarkScheduledTaken(ctx, b.userID, ids, time.Now()); err != nil {
					log.Printf("last_taked_at %s: %v", b.userID, err)
				}
			}
			return
		}
		log.Printf("ambil scheduled chat %s: %v", b.userID, err)
		if !retry {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(30 * time.Second):
		}
	}
}
