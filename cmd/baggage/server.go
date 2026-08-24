package main

import (
	"net/http"

	"baggagesort/internal/service"
)

func NewServer(svc *service.Service, cfg Config) *http.Server {
	mux := http.NewServeMux()
	handlers := &Handlers{svc: svc, console: cfg.Console}
	mux.HandleFunc("/health", handlers.Health)
	mux.HandleFunc("/console", handlers.ConsolePage)
	mux.HandleFunc("/api/console", handlers.ConsoleAPI)
	mux.HandleFunc("/api/flights", handlers.Flights)
	mux.HandleFunc("/api/segments", handlers.Segments)
	mux.HandleFunc("/api/baggage", handlers.BaggageList)
	mux.HandleFunc("/api/readers", handlers.Readers)
	mux.HandleFunc("/api/readers/register", handlers.RegisterReader)
	mux.HandleFunc("/api/schedule", handlers.Schedule)
	mux.HandleFunc("/api/reconcile", handlers.Reconcile)
	mux.HandleFunc("/api/history", handlers.History)
	mux.HandleFunc("/api/position", handlers.Position)
	mux.HandleFunc("/api/stats", handlers.Stats)
	mux.HandleFunc("/api/checkin", handlers.CheckIn)
	mux.HandleFunc("/api/scan", handlers.Scan)
	mux.HandleFunc("/api/locate", handlers.Locate)
	mux.HandleFunc("/api/carousel", handlers.ChangeCarousel)
	mux.HandleFunc("/api/segment", handlers.SwitchSegment)
	mux.HandleFunc("/api/reroute", handlers.Reroute)
	mux.HandleFunc("/api/reroute/complete", handlers.CompleteReroute)
	mux.HandleFunc("/api/handoff", handlers.Handoff)
	mux.HandleFunc("/api/recover", handlers.Recover)
	return &http.Server{Addr: cfg.Addr, Handler: mux}
}
