package service

import (
	"fmt"
	"strings"
	"time"
)

// GreetingInput captures the payload coming from controllers.
type GreetingInput struct {
	Name string
}

// GreetingResponse models the data sent back to callers.
type GreetingResponse struct {
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// GreetingService exposes the supported greeting operations.
type GreetingService interface {
	GetGreeting(name string) GreetingResponse
	CreateGreeting(input GreetingInput) GreetingResponse
}

type greetingService struct{}

// NewGreetingService wires up the default greeting service implementation.
func NewGreetingService() GreetingService {
	return &greetingService{}
}

func (g *greetingService) GetGreeting(name string) GreetingResponse {
	return GreetingResponse{
		Message:   fmt.Sprintf("Hello, %s!", fallbackName(name)),
		Timestamp: time.Now().UTC(),
	}
}

func (g *greetingService) CreateGreeting(input GreetingInput) GreetingResponse {
	return GreetingResponse{
		Message:   fmt.Sprintf("Nice to meet you, %s. Your greeting is recorded.", fallbackName(input.Name)),
		Timestamp: time.Now().UTC(),
	}
}

func fallbackName(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "friend"
	}
	return trimmed
}

