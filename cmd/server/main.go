package main

import (
	"fmt"
	"log"
	"net/http"

	"tekoa/internal/shared"
	"tekoa/internal/shared/handlers"
	"tekoa/internal/shared/logger"
	"tekoa/internal/shared/repositories"
	"tekoa/internal/shared/services"
)

func main() {
	shared.LoadEnv()

	if err := shared.ConnectDB(); err != nil {
		logger.Logger.Error("DB connection error", "error", err)
		return
	}

	mux := http.NewServeMux()

	repos := repositories.NewRepositories()
	services := services.NewServices(repos)
	handlers.NewHandlers(services, mux)

	addr := ":" + shared.Env.Api_port

	corsHandler := shared.ConfigCors(mux)
	logger.Logger.Info(fmt.Sprintf("Server listening on %s", addr))
	if err := http.ListenAndServeTLS(addr, "C:/Users/gmarq/rede_social/certs/192.168.93.83+1.pem", "C:/Users/gmarq/rede_social/certs/192.168.93.83+1-key.pem", corsHandler); err != nil {
		log.Fatalf("Server error: %v", err)
		logger.Logger.Error(fmt.Sprintf("Server error: %v", err))
	}
}
