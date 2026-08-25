package main

import (
	"example.com/drill-sentinel/internal/api"
	"example.com/drill-sentinel/internal/clock"
	"example.com/drill-sentinel/internal/domain"
	"example.com/drill-sentinel/internal/id"
	"example.com/drill-sentinel/internal/service"
	"example.com/drill-sentinel/internal/store"
	"log"
	"net/http"
	"os"
)

func main() {
	address := os.Getenv("DRILL_SENTINEL_ADDR")
	if address == "" {
		address = "127.0.0.1:18082"
	}
	memory := store.New()
	if err := store.Seed(memory, clock.System{}.Now()); err != nil {
		log.Fatal(err)
	}
	engine := service.New(memory, id.New("ds"), clock.System{})
	engine.Subscribe(func(event domain.Event) { _ = event.ID })
	server := api.New(engine)
	log.Printf("drill-sentinel listening on %s", address)
	log.Fatal(http.ListenAndServe(address, server.Handler()))
}
