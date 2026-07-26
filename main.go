package main

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/Zokardoharsh/Image-compressor/config"
	"github.com/Zokardoharsh/Image-compressor/images"
	loggers "github.com/Zokardoharsh/Image-compressor/images/loggers"
	"github.com/Zokardoharsh/Image-compressor/storage"
)

func main() {

	// Connect Database
	db, err := config.ConnectDatabase()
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

	loggers.Logger.Log(
		"level", "info",
		"message", "Server started",
		"port", "8080",
	)

	// Start Server
	if err := http.ListenAndServe(":8080", router); err != nil {
		loggers.Logger.Log(
			"level", "error",
			"message", "Server failed",
			"error", err,
		)
	}
}