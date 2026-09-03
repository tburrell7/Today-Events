package events

import "net/http"

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) RegisterRoutes() *http.ServeMux {
	r := http.NewServeMux()
	r.HandleFunc("GET /", getEvents)

	return r
}

func getEvents(w http.ResponseWriter, r *http.Request) {

}
