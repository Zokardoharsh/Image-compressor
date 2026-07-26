package mocks

// ImageService is a simple mock implementation of the images.Service interface.
type ImageService struct {
	HealthCheckFn func() string
}

// NewImageService creates a new mock service with default behavior.
func NewImageService() *ImageService {
	return &ImageService{}
}

// HealthCheck returns the mocked health status.
func (m *ImageService) HealthCheck() string {
	if m.HealthCheckFn != nil {
		return m.HealthCheckFn()
	}

	return "Application is running"
}
