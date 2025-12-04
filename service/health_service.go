package service

import "time"

// HealthResponse carries application status details.
type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

// HealthService abstracts the health probe use case.
type HealthService interface {
	Status() HealthResponse
}

type healthService struct{}

// NewHealthService creates a no-dependency health service implementation.
func NewHealthService() HealthService {
	return &healthService{}
}

func (h *healthService) Status() HealthResponse {
	return HealthResponse{
		Status:    "ok",
		Timestamp: time.Now().UTC(),
	}
}

