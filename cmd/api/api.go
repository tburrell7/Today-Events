package main

import (
	"log"
	"net/http"
	"today-events/internal/controllers"
	"today-events/internal/repositories"
	"today-events/internal/services/events"
)

type APIServer struct {
	cfg        config
	repository controllers.EventRepository
	controller *controllers.EventController
	handler    *events.Handler
}

type config struct {
	addr string
}

func NewAPIServer(addr string) *APIServer {
	repository := repositories.NewInMemoryEventRepository()
	controller := controllers.NewEventController(repository)
	handler := events.NewHandler(controller)

	return &APIServer{
		cfg:        config{addr: addr},
		repository: repository,
		controller: controller,
		handler:    handler,
	}
}

func (s *APIServer) Run() error {

	eventRouter := s.handler.RegisterRoutes()

	router := http.NewServeMux()
	router.Handle("/events/", eventRouter)

	log.Println("Starting server on port", s.cfg.addr)
	return http.ListenAndServe(s.cfg.addr, router)
}
