package main

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/Zokardoharsh/Image-compressor/images"
	logger "github.com/Zokardoharsh/Image-compressor/images/loggers"
)

func main() {

	// Create service
	service := images.NewService()

	// Create router
	router := mux.NewRouter()

	// Register handlers
	images.MakeHandler(service, router, logger.Logger)

	// Start server
	logger.Logger.Log(
		"level", "info",
		"message", "Server started",
		"port", "8080",
	)

	if err := http.ListenAndServe(":8080", router); err != nil {
		logger.Logger.Log(
			"level", "error",
			"err", err,
		)
	}
}
