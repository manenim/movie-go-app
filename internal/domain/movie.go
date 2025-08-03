package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)


type Movie struct {
	ID          uuid.UUID 
	Title       string    
	Genre       string    
	ReleaseYear int32     
	CreatedAt   time.Time 
	UpdatedAt   time.Time 
}

type MovieRepository interface {
	Create(ctx context.Context, m Movie) (Movie, error) 
	GetMovie(ctx context.Context, id uuid.UUID) (Movie, error)
	ListMovies(ctx context.Context) ([]Movie, error)
}