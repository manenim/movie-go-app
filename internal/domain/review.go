package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Review struct {
	ID           uuid.UUID 
	MovieID      uuid.UUID 
	ReviewerName string    
	Rating       int32     
	Comment      string    
	CreatedAt    time.Time 
	UpdatedAt    time.Time 
}

type ReviewRepository interface {
	Create(ctx context.Context, r Review) (Review, error)
	ListReviews(ctx context.Context) ([]Review, error)
}

