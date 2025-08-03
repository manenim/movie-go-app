package services

import (
	"context"

	"github.com/manenim/movie-app/internal/domain"
)

type ReviewService interface {
	Create(ctx context.Context, m domain.Review) (domain.Review, error) 
	ListReviews(ctx context.Context) ([]domain.Review, error)
}

type reviewService struct {
	repo domain.ReviewRepository
}

func NewReviewService(r domain.ReviewRepository) ReviewService {
	return &reviewService{repo: r}
}


func (s *reviewService) Create(ctx context.Context, m domain.Review) (domain.Review, error) {
	return s.repo.Create(ctx, m)
}


func (s *reviewService) ListReviews(ctx context.Context) ([]domain.Review, error) {
	return s.repo.ListReviews(ctx)
}

