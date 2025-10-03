package logger

import (
	"log"
	"log/slog"
	"os"
)

var Logger *slog.Logger

func init() {
	// arquivo
	file, err := os.OpenFile("logs", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("erro ao abrir arquivo de log: %v", err)
	}

	opts := &slog.HandlerOptions{Level: slog.LevelDebug}

	// Handlers separados
	jsonHandler := slog.NewJSONHandler(file, opts)
	textHandler := slog.NewTextHandler(os.Stdout, opts)

	// Multi
	multi := NewMultiHandler(jsonHandler, textHandler)

	// Logger global
	Logger = slog.New(multi)
}
