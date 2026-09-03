package events

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"today-events/internal/controllers"
)

type mockController struct {
	events []controllers.Event
}

func (m *mockController) CreateEvent(input controllers.EventInput) (controllers.Event, error) {
	event := controllers.Event{Title: input.Title}
	m.events = append(m.events, event)
	return event, nil
}

func (m *mockController) ListEvents() ([]controllers.Event, error) {
	return m.events, nil
}

func TestCreateEventAddsToEventList(t *testing.T) {
	controller := &mockController{}
	handler := NewHandler(controller)

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"title":"Launch","date":"2026-09-03T12:00:00Z"}`))
	res := httptest.NewRecorder()

	handler.createEvent(res, req)

	list := controller.events
	if len(list) != 1 {
		t.Fatalf("expected 1 event in the list, got %d", len(list))
	}

	if list[0].Title != "Launch" {
		t.Fatalf("expected event title to be Launch, got %q", list[0].Title)
	}
}
