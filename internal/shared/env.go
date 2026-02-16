package shared

import (
	"fmt"
	"os"
	"tekoa/internal/shared/logger"
	"tekoa/internal/shared/models"

	"github.com/joho/godotenv"
)

var Env *models.EnvConfig

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		logger.Logger.Error("Falha ao carregar variáveis de ambiente", "error", err)
		return
	}

	logger.Logger.Info("Carregando variáveis de ambiente")
	Env = &models.EnvConfig{
		Api_port: os.Getenv("API_PORT"),
		Db_host:  os.Getenv("DB_HOST"),
		Db_port:  os.Getenv("DB_PORT"),
		Db_user:  os.Getenv("DB_USER"),
		Db_pass:  os.Getenv("DB_PASS"),
		Db_name:  os.Getenv("DB_NAME"),
		Db_ssl:   os.Getenv("DB_SSLMODE"),
	}

	validate()
}

func validate() {
	required := map[string]string{
		"API_PORT":   Env.Api_port,
		"DB_HOST":    Env.Db_host,
		"DB_PORT":    Env.Db_port,
		"DB_USER":    Env.Db_user,
		"DB_PASS":    Env.Db_pass,
		"DB_NAME":    Env.Db_name,
		"DB_SSLMODE": Env.Db_ssl,
	}

	for key, value := range required {
		if value == "" {
			logger.Logger.Error(fmt.Sprintf("Variável de ambiente obrigatória não definida: %s, error", key), "error", nil)
			panic(fmt.Sprintf("Variável de ambiente obrigatória não definida: %s", key))
		}
	}

	logger.Logger.Info("Todas as variáveis de ambiente carregadas.")
}
