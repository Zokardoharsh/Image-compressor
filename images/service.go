package images

type Service interface {
	HealthCheck() string
}

type service struct{}

func NewService() Service {
	return &service{}
}

func (s *service) HealthCheck() string {
	return "Application is running"
}