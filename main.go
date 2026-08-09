package main

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rs/cors"

	"github.com/Zokardoharsh/Image-compressor/config"
	"github.com/Zokardoharsh/Image-compressor/images"
	loggers "github.com/Zokardoharsh/Image-compressor/images/loggers"
	"github.com/Zokardoharsh/Image-compressor/storage"
)

func main() {

	// Load Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		loggers.Logger.Log(
			"level", "error",
			"message", "Failed to load configuration",
			"error", err,
		)
		return
	}

	// Connect Database
	db, err := config.ConnectDatabase(cfg)
	if err != nil {
		loggers.Logger.Log(
			"level", "error",
			"message", "Failed to connect database",
			"error", err,
		)
		return
	}
	defer db.Close()

	// Create Repository
	repository := images.NewRepository(db)

	// Create Storage
	localStorage := storage.NewLocalStorage()

	// Create Service
	service := images.NewService(
		repository,
		localStorage,
	)

	// Create Router
	router := mux.NewRouter()

	// Register Handlers
	images.MakeHandler(
		service,
		router,
		loggers.Logger,
	)

	// Configure CORS
	corsHandler := cors.New(cors.Options{
		AllowedOrigins: []string{
			cfg.CORSAllowedOrigins,
		},
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodOptions,
		},
		AllowedHeaders: []string{
			"Content-Type",
		},
	})

	handler := corsHandler.Handler(router)

	loggers.Logger.Log(
		"level", "info",
		"message", "Server started",
		"port", cfg.AppPort,
	)

	// Start Server
	if err := http.ListenAndServe(
		":"+cfg.AppPort,
		handler,
	); err != nil {
		loggers.Logger.Log(
			"level", "error",
			"message", "Server failed",
			"error", err,
		)
	}
}
