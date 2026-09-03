package events

import (
	"encoding/json"
	"net/http"
	"time"
)

type Handler struct {
	events *[]Event
}

type EventInput struct {
	Title string `json:"title"`
	Date  string `json:"date"`
}

type Event struct {
	Title string    `json:"title"`
	Date  time.Time `json:"date"`
}

func NewHandler(eventList *[]Event) *Handler {
	if eventList == nil {
		list := make([]Event, 0)
		eventList = &list
	}

	return &Handler{events: eventList}
}

func (h *Handler) RegisterRoutes() *http.ServeMux {
	r := http.NewServeMux()
	r.HandleFunc("GET /", h.getEvents)
	r.HandleFunc("POST /", h.createEvent)

	return r
}

func (h *Handler) getEvents(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(*h.events); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) createEvent(w http.ResponseWriter, req *http.Request) {
	decoder := json.NewDecoder(req.Body)
	var ei EventInput
	if err := decoder.Decode(&ei); err != nil {
		http.Error(w, "invalid event payload", http.StatusBadRequest)
		return
	}

	t, err := time.Parse(time.RFC3339, ei.Date)
	if err != nil {
		http.Error(w, "invalid date format; expected RFC3339", http.StatusBadRequest)
		return
	}

	e := Event{Title: ei.Title, Date: t}
	*h.events = append(*h.events, e)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(e); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
