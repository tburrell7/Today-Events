package events

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateEventAddsToEventList(t *testing.T) {
	list := make([]Event, 0)
	handler := NewHandler(&list)

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"title":"Launch","date":"2026-09-03T12:00:00Z"}`))
	res := httptest.NewRecorder()

	handler.createEvent(res, req)

	if len(list) != 1 {
		t.Fatalf("expected 1 event in the list, got %d", len(list))
	}

	if list[0].Title != "Launch" {
		t.Fatalf("expected event title to be Launch, got %q", list[0].Title)
	}
}
