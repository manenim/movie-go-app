package repository

import (
	"context"

	db "github.com/manenim/movie-app/internal/db/sqlc"
	"github.com/manenim/movie-app/internal/domain"
)

type reviewRepository struct {
	query *db.Queries
}

func NewReviewRepository (q *db.Queries) domain.ReviewRepository {
	return &reviewRepository{query: q}
}

func (r *reviewRepository) Create (ctx context.Context, m domain.Review) (domain.Review, error) {
	arg := db.CreateReviewParams{
		MovieID: m.MovieID,
		ReviewerName: m.ReviewerName,
		Rating: m.Rating,
		Comment: m.Comment,
	}

	row, err := r.query.CreateReview(ctx, arg)

	if err != nil {
		return domain.Review{}, err
	}

	return mapReviewToRow(&row), nil
}


func (r *reviewRepository) ListReviews(ctx context.Context) ([]domain.Review, error) {
	rows, err := r.query.ListReviews(ctx)

	if err != nil {
		return []domain.Review{}, err
	}

	reviews := make([]domain.Review, 0, len(rows))
	for _, row := range rows {
		reviews = append(reviews, mapReviewToRow(&row))
	}

	return reviews, nil
}



func mapReviewToRow(row *db.Review) domain.Review {
	return domain.Review{
		ID: row.ID,
		MovieID: row.MovieID,
		ReviewerName: row.ReviewerName,
		Rating: row.Rating,
		Comment: row.Comment,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
