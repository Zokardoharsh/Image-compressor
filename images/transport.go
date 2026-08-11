package images

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	kithttp "github.com/go-kit/kit/transport/http"
	kitlog "github.com/go-kit/log"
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

	resizeHandler := kithttp.NewServer(
		MakeResizeEndpoint(s),
		decodeResizeRequest,
		encodeHealthResponse,
		opts...,
	)

	r.Handle("/api/v1/health", healthHandler).Methods("GET")
	r.Handle("/api/v1/images/resize", resizeHandler).Methods("POST")
	r.Handle("/api/v1/images/{id}", resizeHandler).Methods("GET")

	return r
}

func decodeResizeRequest(_ context.Context, r *http.Request) (interface{}, error) {

	err := r.ParseMultipartForm(20 << 20) // 20 MB
	if err != nil {
		return nil, fmt.Errorf("failed to parse multipart form: %w", err)
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		return nil, fmt.Errorf("image file is required")
	}

	width, err := strconv.Atoi(r.FormValue("width"))
	if err != nil {
		return nil, fmt.Errorf("invalid width")
	}

	height, err := strconv.Atoi(r.FormValue("height"))
	if err != nil {
		return nil, fmt.Errorf("invalid height")
	}

	return ResizeRequest{
		File:   file,
		Header: header,
		Width:  width,
		Height: height,
	}, nil
}
