package services

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/manenim/movie-app/internal/domain"
	"github.com/manenim/movie-app/internal/events"
)

type MovieService interface {
	Create(ctx context.Context, m domain.Movie) (domain.Movie, error) 
	GetMovie(ctx context.Context, id uuid.UUID) (domain.Movie, error)
	ListMovies(ctx context.Context) ([]domain.Movie, error)
}

type movieService struct {
	repo domain.MovieRepository
	publisher domain.EventPublisher
}

func NewMovieService(r domain.MovieRepository, p domain.EventPublisher) MovieService {
	return &movieService{repo: r, publisher: p}
}


func (s *movieService) Create(ctx context.Context, m domain.Movie) (domain.Movie, error) {
	createdMovie, err := s.repo.Create(ctx, m)
	if err != nil {
		return domain.Movie{}, err
	}

	// 2️⃣ Prepare Kafka event payload
	event := events.NewMovieCreatedEvent(createdMovie)
	payload, _ := json.Marshal(event) // Convert event to JSON

	// 3️⃣ Publish event to "movies-topic"
	//    Key = Movie ID (ensures same movie always goes to the same partition)
	_ = s.publisher.Publish("movies-topic", createdMovie.ID.String(), payload)

	return createdMovie, nil
}

func (s *movieService) GetMovie(ctx context.Context, id uuid.UUID) (domain.Movie, error) {
	return s.repo.GetMovie(ctx, id)
}

func (s *movieService) ListMovies(ctx context.Context) ([]domain.Movie, error) {
	return s.repo.ListMovies(ctx)
}

