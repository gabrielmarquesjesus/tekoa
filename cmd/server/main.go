package main

import (
	"log"
	"net/http"

	"tekoa/internal/shared"
	"tekoa/internal/shared/handlers"
	"tekoa/internal/shared/repositories"
	"tekoa/internal/shared/services"
)

func main() {
	shared.LoadEnv()

	if err := shared.ConnectDB(); err != nil {
		log.Fatalf("DB connection error: %v", err)
	}

	if err := shared.RunMigrations(); err != nil {
		log.Fatalf("Migration error: %v", err)
	}

	mux := http.NewServeMux()

	repos := repositories.NewRepositories()
	services := services.NewServices(repos)
	handlers.NewHandlers(services, mux)

	addr := shared.GetServerAddr()

	corsHandler := shared.ConfigCors(mux)
	log.Printf("Server running at %s", addr)
	if err := http.ListenAndServe(addr, corsHandler); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
