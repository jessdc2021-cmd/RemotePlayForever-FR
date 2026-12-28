package core

import (
	"errors"
	"sync"
	"time"
)

var ErrDenied = errors.New("guest non approuvé ou permission absente")
var ErrStale = errors.New("séquence périmée")

type GuestState struct {
	Seq       uint64   `json:"seq"`
	Keys      []string `json:"keys"`
	Buttons   []int    `json:"buttons"`
	MouseX    int      `json:"x"`
	MouseY    int      `json:"y"`
	MouseDown bool     `json:"mouseDown"`
}
type Permissions struct {
	Keyboard bool `json:"keyboard"`
	Mouse    bool `json:"mouse"`
	Gamepad  bool `json:"gamepad"`
}
type Guest struct {
	Approved bool
	Perm     Permissions
	State    GuestState
	Last     time.Time
}
type Sink interface {
	Apply(keys []string, mouseX, mouseY int, mouseDown bool)
}
type Hub struct {
	mu      sync.Mutex
	guests  map[string]*Guest
	sink    Sink
	timeout time.Duration
}

func New(s Sink, timeout time.Duration) *Hub {
	return &Hub{guests: map[string]*Guest{}, sink: s, timeout: timeout}
}
func (h *Hub) Join(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.guests[id] = &Guest{Last: time.Now()}
}
func (h *Hub) Approve(id string, p Permissions) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	g := h.guests[id]
	if g == nil {
		return false
	}
	g.Approved = true
	g.Perm = p
	return true
}
func (h *Hub) Update(id string, s GuestState) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	g := h.guests[id]
	if g == nil || !g.Approved {
		return ErrDenied
	}
	if s.Seq <= g.State.Seq {
		return ErrStale
	}
	if !g.Perm.Keyboard {
		s.Keys = nil
	}
	if !g.Perm.Mouse {
		s.MouseDown = false
	}
	g.State = s
	g.Last = time.Now()
	h.apply()
	return nil
}
func (h *Hub) Release(id string) { h.mu.Lock(); defer h.mu.Unlock(); delete(h.guests, id); h.apply() }
func (h *Hub) Revoke(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if g := h.guests[id]; g != nil {
		g.Approved = false
		g.State = GuestState{}
	}
	h.apply()
}
func (h *Hub) ReleaseAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, g := range h.guests {
		g.State = GuestState{}
	}
	h.apply()
}
func (h *Hub) Expire(now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, g := range h.guests {
		if h.timeout > 0 && now.Sub(g.Last) > h.timeout {
			delete(h.guests, id)
		}
	}
	h.apply()
}
func (h *Hub) Count() int { h.mu.Lock(); defer h.mu.Unlock(); return len(h.guests) }
func (h *Hub) apply() {
	counts := map[string]int{}
	mx, my := 0, 0
	down := false
	for _, g := range h.guests {
		if !g.Approved {
			continue
		}
		for _, k := range g.State.Keys {
			counts[k]++
		}
		if g.Perm.Mouse {
			mx, my = g.State.MouseX, g.State.MouseY
			down = down || g.State.MouseDown
		}
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	if h.sink != nil {
		h.sink.Apply(keys, mx, my, down)
	}
}
