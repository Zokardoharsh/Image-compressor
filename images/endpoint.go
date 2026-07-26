package images

import (
	"context"

	"github.com/go-kit/kit/endpoint"
)

type HealthRequest struct{}

type HealthResponse struct {
	Status string `json:"status"`
}

func MakeHealthCheckEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {

		status := s.HealthCheck()

		return HealthResponse{
			Status: status,
		}, nil
	}
}

func MakeResizeEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {

		req := request.(ResizeRequest)

		return s.ResizeImage(ctx, req)
	}
}