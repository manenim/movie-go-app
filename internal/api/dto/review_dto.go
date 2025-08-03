package dto

import (
    "time"

    "github.com/google/uuid"
    "github.com/manenim/movie-app/internal/domain"
)

type CreateReviewRequest struct {
    MovieID  uuid.UUID `json:"movie_id" binding:"required"`
    Reviewer string    `json:"reviewer" binding:"required"`
    Rating   int32     `json:"rating" binding:"required"`
    Comment  string    `json:"comment"`
}

type ReviewResponse struct {
    ID        uuid.UUID `json:"id"`
    MovieID   uuid.UUID `json:"movie_id"`
    Reviewer  string    `json:"reviewer"`
    Rating    int32     `json:"rating"`
    Comment   string    `json:"comment"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

func (r *CreateReviewRequest) ToDomain() *domain.Review {
    return &domain.Review{
        MovieID:  r.MovieID,
        ReviewerName: r.Reviewer,
        Rating:   r.Rating,
        Comment:  r.Comment,
    }
}

func ToReviewResponse(r domain.Review) ReviewResponse {
    return ReviewResponse{
        ID:        r.ID,
        MovieID:   r.MovieID,
        Reviewer:  r.ReviewerName,
        Rating:    r.Rating,
        Comment:   r.Comment,
        CreatedAt: r.CreatedAt,
        UpdatedAt: r.UpdatedAt,
    }
}

func ToReviewResponses(reviews []domain.Review) []ReviewResponse {
    responses := make([]ReviewResponse, len(reviews))
    for i, r := range reviews {
        responses[i] = ToReviewResponse(r)
    }
    return responses
}
