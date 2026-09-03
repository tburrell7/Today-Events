package controllers

import (
	"time"
)

type EventRepository interface {
	List() ([]Event, error)
	Create(Event) error
}

type EventInput struct {
	Title string `json:"title"`
	Date  string `json:"date"`
}

type Event struct {
	Title string    `json:"title"`
	Date  time.Time `json:"date"`
}

type EventController struct {
	repository EventRepository
}

func NewEventController(repository EventRepository) *EventController {
	return &EventController{repository: repository}
}

func (ec *EventController) CreateEvent(input EventInput) (Event, error) {
	date, err := time.Parse(time.RFC3339, input.Date)
	if err != nil {
		return Event{}, err
	}

	e := Event{Title: input.Title, Date: date}
	if err := ec.repository.Create(e); err != nil {
		return Event{}, err
	}

	return e, nil
}

func (ec *EventController) ListEvents() ([]Event, error) {
	return ec.repository.List()
}
