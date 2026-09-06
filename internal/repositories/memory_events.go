package repositories

import (
	"sync"
	"time"
	"today-events/internal/controllers"

	"uuid"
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

func (r *InMemoryEventRepository) Create(input controllers.CreateEventInput) (controllers.Event, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	event := controllers.Event{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Title:     input.Title,
		Date:      input.Date,
	}

	r.events = append(r.events, event)
	return event, nil
}
