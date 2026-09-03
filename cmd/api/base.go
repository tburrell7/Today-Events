package api

import (
	"fmt"
	"net/http"
)

func baseRoute(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Running Today-Events")
}

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) RegisterRoutes() *http.ServeMux {
	r := http.NewServeMux()
	r.HandleFunc("GET /", baseRoute)

	return r
}
