package events

import (
	"encoding/json"
	"net/http"
	"today-events/internal/controllers"

	"github.com/go-playground/validator/v10"
)

type Controller interface {
	CreateEvent(controllers.CreateEventReq) (controllers.Event, error)
	ListEvents() ([]controllers.Event, error)
}

type Handler struct {
	controller Controller
}

func NewHandler(controller Controller) *Handler {
	return &Handler{controller: controller}
}

var validate = validator.New(validator.WithRequiredStructEnabled())

func (h *Handler) RegisterRoutes() *http.ServeMux {
	r := http.NewServeMux()
	r.HandleFunc("GET /events", h.getEvents)
	r.HandleFunc("POST /events", h.createEvent)

	return r
}

func (h *Handler) getEvents(w http.ResponseWriter, _ *http.Request) {
	events, err := h.controller.ListEvents()
	if err != nil {
		http.Error(w, "could not list events", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(events); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) createEvent(w http.ResponseWriter, req *http.Request) {
	var input controllers.CreateEventReq
	if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
		http.Error(w, "invalid event payload", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(input); err != nil {
		validationErrors := err.(validator.ValidationErrors)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":   "Validation failed",
			"details": validationErrors.Error(),
		})
		return
	}

	event, err := h.controller.CreateEvent(input)
	if err != nil {
		http.Error(w, "invalid date format; expected RFC3339", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(event); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
