package repositories

import (
	"sync"
	"today-events/internal/controllers"
)

type InMemoryEventRepository struct {
	mu     sync.RWMutex
	events []controllers.Event
}

func NewInMemoryEventRepository() *InMemoryEventRepository {
	return &InMemoryEventRepository{events: make([]controllers.Event, 0)}
}

func (r *InMemoryEventRepository) List() ([]controllers.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return append([]controllers.Event(nil), r.events...), nil
}

func (r *InMemoryEventRepository) Create(event controllers.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.events = append(r.events, event)
	return nil
}
