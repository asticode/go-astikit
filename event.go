package astikit

import (
	"sync"
)

type EventHandler func(payload any) (delete bool)

type EventName string

type EventRemover func()

type EventManager struct {
	hs map[EventName][]*EventHandler
	m  sync.Mutex
}

func NewEventManager() *EventManager {
	return &EventManager{
		hs: make(map[EventName][]*EventHandler),
	}
}

func (m *EventManager) On(n EventName, h EventHandler) EventRemover {
	m.m.Lock()
	defer m.m.Unlock()
	m.hs[n] = append(m.hs[n], &h)
	return func() { m.off(n, &h) }
}

func (m *EventManager) off(n EventName, h *EventHandler) {
	m.m.Lock()
	defer m.m.Unlock()
	for i := 0; i < len(m.hs[n]); i++ {
		if h == m.hs[n][i] {
			m.hs[n] = append(m.hs[n][:i], m.hs[n][i+1:]...)
		}
	}
}

func (m *EventManager) Emit(n EventName, payload any) {
	m.m.Lock()
	hs := m.hs[n]
	m.m.Unlock()
	for _, h := range hs {
		if delete := (*h)(payload); delete {
			m.off(n, h)
		}
	}
}
