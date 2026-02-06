package main

import (
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/sakran2/krapao/internal/database"
	"github.com/sakran2/krapao/internal/handlers"
	"github.com/sakran2/krapao/internal/logger"
)

func main() {
	// 1. Load .env file
	if err := godotenv.Load(); err != nil {
		// ไม่ใช้ logger ตรงนี้เพราะยังไม่ได้ init
		println("No .env file found, using system environment variables")
	}

	// 2. Initialize Logger
	logger.Init()

	// 3. Connect to Postgres
	database.ConnectDB()

	// 4. Setup Routes
	http.HandleFunc("/webhook", handlers.LineWebhookHandler)

	// 5. Start Server
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	logger.Info().
		Str("port", port).
		Msg("🚀 Krapao Webhook API is running")

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		logger.Fatal().Err(err).Msg("Server failed to start")
	}
}
