package review

import (
	"github.com/google/uuid"
	"github.com/manenim/movie-app/internal/domain"
	"github.com/manenim/movie-app/pb"
)


func ToReviewDomain(req *pb.CreateReviewRequest) (*domain.Review, error) {
	movieId, err := uuid.Parse(req.MovieId)
	if err != nil {
		return nil, err
	}
	return &domain.Review{
		ID: uuid.Nil,
		MovieID: movieId,
		ReviewerName: req.Reviewer,
		Rating: req.Rating,
		Comment: req.Comment,
		}, nil
}


func ToReviewProto(r *domain.Review) *pb.Review {
	return &pb.Review{
		Id: r.ID.String(),
		MovieId: r.MovieID.String(),
		Reviewer: r.ReviewerName,
		Rating: r.Rating,
		Comment: r.Comment,
		CreatedAt: r.CreatedAt.String(),
		UpdatedAt: r.UpdatedAt.String(),
	}
}
