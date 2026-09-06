package events_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"today-events/internal/controllers"
	"today-events/internal/repositories"
	"today-events/internal/services/events"

	"github.com/go-faker/faker/v4"
)

func newTestHandler(repository *repositories.InMemoryEventRepository) *events.Handler {
	controller := controllers.NewEventController(repository)
	return events.NewHandler(controller)
}

func eventFactory() controllers.CreateEventInput {
	return controllers.CreateEventInput{
		Title: faker.Word(),
		Date:  time.Unix(faker.UnixTime(), 0),
	}
}

func TestCreateEvent(t *testing.T) {
	existingEvent := eventFactory()

	tests := []struct {
		name    string
		input   controllers.CreateEventReq
		events  []controllers.CreateEventInput
		resCode int
	}{
		{
			name: "Creates event with no existing events",
			input: controllers.CreateEventReq{
				Title: "Test Title",
				Date:  time.Now().Format(time.RFC3339),
			},
			events:  nil,
			resCode: http.StatusCreated,
		},
		{
			name: "Creates event with existing events",
			input: controllers.CreateEventReq{
				Title: "Test Title",
				Date:  time.Now().Format(time.RFC3339),
			},
			events:  []controllers.CreateEventInput{existingEvent},
			resCode: http.StatusCreated,
		},
		{
			name: "Returns 400 with invalid date type",
			input: controllers.CreateEventReq{
				Title: "Test Title",
				Date:  "not-a-date",
			},
			events:  nil,
			resCode: http.StatusBadRequest,
		},
		{
			name: "Returns 400 with empty title",
			input: controllers.CreateEventReq{
				Title: "",
				Date:  time.Now().Format(time.RFC3339),
			},
			events:  nil,
			resCode: http.StatusBadRequest,
		},
		{
			name: "Returns 400 with empty date",
			input: controllers.CreateEventReq{
				Title: "Test Title",
				Date:  "",
			},
			events:  nil,
			resCode: http.StatusBadRequest,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			payload, err := json.Marshal(test.input)
			if err != nil {
				t.Fatal(err)
			}

			repository := repositories.NewInMemoryEventRepository()
			handler := newTestHandler(repository)

			for _, event := range test.events {
				repository.Create(event)
			}

			req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader(payload))
			res := httptest.NewRecorder()

			handler.RegisterRoutes().ServeHTTP(res, req)

			if res.Code != test.resCode {
				t.Fatalf("expected status %d, got %d", test.resCode, res.Code)
			}
		})
	}
}

func TestGetEvents(t *testing.T) {

	existingEvents := []controllers.CreateEventInput{eventFactory(), eventFactory()}
	tests := []struct {
		name   string
		events []controllers.CreateEventInput
	}{
		{
			name:   "Returns 0 events when none exist",
			events: nil,
		},
		{
			name:   "Returns all existing events",
			events: existingEvents,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := repositories.NewInMemoryEventRepository()
			for _, event := range test.events {
				if _, err := repository.Create(event); err != nil {
					t.Fatal(err)
				}
			}
			handler := newTestHandler(repository)
			req := httptest.NewRequest(http.MethodGet, "/events", nil)
			res := httptest.NewRecorder()
			handler.RegisterRoutes().ServeHTTP(res, req)

			if res.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
			}

			var actual []controllers.Event
			if err := json.NewDecoder(res.Body).Decode(&actual); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			if len(actual) != len(test.events) {
				t.Fatalf("expected %d events, got %d", len(test.events), len(actual))
			}

			for index, expected := range test.events {
				if actual[index].Title != expected.Title {
					t.Errorf("event %d: expected title %q, got %q", index, expected.Title, actual[index].Title)
				}
			}
		})
	}
}
