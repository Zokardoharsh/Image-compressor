package images

import (
	"context"
	"encoding/json"
	"net/http"

	kitlog "github.com/go-kit/log"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
)

// decodeHealthRequest converts the HTTP request into a HealthRequest.
func decodeHealthRequest(_ context.Context, r *http.Request) (interface{}, error) {
	return HealthRequest{}, nil
}

// encodeHealthResponse writes the response as JSON.
func encodeHealthResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(response)
}

// customErrorEncoder writes errors as JSON and logs them.
func customErrorEncoder(_ context.Context, err error, w http.ResponseWriter) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": err.Error(),
	})
}

// MakeHandler registers all HTTP routes.
func MakeHandler(s Service, r *mux.Router, logger kitlog.Logger) *mux.Router {

	opts := []kithttp.ServerOption{
		kithttp.ServerErrorLogger(logger),
		kithttp.ServerErrorEncoder(customErrorEncoder),
	}

	healthHandler := kithttp.NewServer(
		MakeHealthCheckEndpoint(s),
		decodeHealthRequest,
		encodeHealthResponse,
		opts...,
	)

	r.Handle("/api/v1/health", healthHandler).Methods("GET")

	return r
}