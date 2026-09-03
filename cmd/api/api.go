package api

import (
	"log"
	"net/http"
	"today-events/services/events"
)

type APIServer struct {
	addr string
}

func NewAPIServer(addr string) *APIServer {
	return &APIServer{addr: addr}
}

func (s *APIServer) Run() error {
	baseHandler := NewHandler()
	baseRouter := baseHandler.RegisterRoutes()

	// db dependency injection here
	eventHandler := events.NewHandler()
	eventRouter := eventHandler.RegisterRoutes()

	router := http.NewServeMux()
	router.Handle("/", baseRouter)
	router.Handle("/events/", http.StripPrefix("/events", eventRouter))

	log.Println("Starting server on port", s.addr)
	return http.ListenAndServe(s.addr, router)
}
