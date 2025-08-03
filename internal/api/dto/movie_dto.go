package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/manenim/movie-app/internal/domain"
)


type CreateMovieRequest struct {
	Title       string `json:"title"`
	Genre       string `json:"genre"`
	ReleaseYear int32  `json:"release_year"`
}

type MovieResponse struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Genre       string    `json:"genre"`
	ReleaseYear int32     `json:"release_year"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}


func (r *CreateMovieRequest) ToDomain() *domain.Movie {
	return &domain.Movie{
		Title: r.Title,
		Genre: r.Genre,
		ReleaseYear: r.ReleaseYear,
	}
}

func ToMovieResponse(m domain.Movie) *MovieResponse {
	return &MovieResponse{
		ID: m.ID,
		Title: m.Title,
		Genre: m.Genre,
		ReleaseYear: m.ReleaseYear,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func ToMovieResponses(movies []domain.Movie) []MovieResponse {
    responses := make([]MovieResponse, len(movies))
    for i, m := range movies {
        responses[i] = *ToMovieResponse(m)
    }
    return responses
}




// MovieCreatedEvent defines the JSON structure sent to Kafka
type MovieCreatedEvent struct {
    ID          uuid.UUID `json:"id"`
    Title       string    `json:"title"`
    Genre       string    `json:"genre"`
    ReleaseYear int32     `json:"release_year"`
    CreatedAt   time.Time `json:"created_at"`
}

// Convert domain.Movie → MovieCreatedEvent
func NewMovieCreatedEvent(m domain.Movie) MovieCreatedEvent {
    return MovieCreatedEvent{
        ID:          m.ID,
        Title:       m.Title,
        Genre:       m.Genre,
        ReleaseYear: m.ReleaseYear,
        CreatedAt:   m.CreatedAt,
    }
}
