package events

import (
	"github.com/manenim/movie-app/internal/api/dto"
	"github.com/manenim/movie-app/internal/domain"
)

// MovieCreatedEvent represents the event structure we will publish to Kafka
type MovieCreatedEvent struct {
	EventType string       `json:"event_type"` // Type of event (useful for consumers)
	Data      dto.MovieCreatedEvent `json:"data"`       // The movie details that were created
}

// Helper function to create a new event from a Movie entity
func NewMovieCreatedEvent(movie domain.Movie) MovieCreatedEvent {
	return MovieCreatedEvent{
		EventType: "MovieCreated",
		Data:      dto.NewMovieCreatedEvent(movie),
	}
}
