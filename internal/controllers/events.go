package controllers

import (
	"time"

	"uuid"
)

type EventRepository interface {
	List() ([]Event, error)
	Create(CreateEventInput) (Event, error)
}

type CreateEventReq struct {
	Title string `json:"title" validate:"required"`
	Date  string `json:"date" validate:"required"`
}

type CreateEventInput struct {
	Title string
	Date  time.Time
}

type Event struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Title     string    `json:"title"`
	Date      time.Time `json:"date"`
}

type EventController struct {
	repository EventRepository
}

func NewEventController(repository EventRepository) *EventController {
	return &EventController{repository}
}

func (ec *EventController) CreateEvent(input CreateEventReq) (Event, error) {
	date, err := time.Parse(time.RFC3339, input.Date)
	if err != nil {
		return Event{}, err
	}

	return ec.repository.Create(CreateEventInput{Title: input.Title, Date: date})
}

func (ec *EventController) ListEvents() ([]Event, error) {
	return ec.repository.List()
}
