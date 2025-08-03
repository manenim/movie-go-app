package review

import (
	"context"

	"github.com/manenim/movie-app/internal/services"
	"github.com/manenim/movie-app/pb"
)

type ReviewGRPCHandler struct {
	service services.ReviewService
	pb.UnimplementedReviewServiceServer
}

func NewReviewGRPCHandler(s services.ReviewService) *ReviewGRPCHandler {
	return &ReviewGRPCHandler{service: s}
}

func (h *ReviewGRPCHandler) CreateReview(ctx context.Context, req *pb.CreateReviewRequest) (*pb.Review, error) {
	reviewRequest, err := ToReviewDomain(req)
	if err != nil {
		return nil, err
	}
	review, err := h.service.Create(ctx, *reviewRequest)
	if err != nil {
		return nil, err
	}
	return ToReviewProto(&review), nil
}
func (h *ReviewGRPCHandler) ListAllReviews(ctx context.Context, req *pb.ListAllReviewsRequest) (*pb.ListAllReviewsResponse, error) {
	reviews, err := h.service.ListReviews(ctx)
	if err != nil {
		return nil, err
	}
	
	response := make([]*pb.Review, 0, len(reviews))
	for _, r := range reviews {
		response = append(response, &pb.Review{
			Id: r.ID.String(),
			MovieId: r.MovieID.String(),
			Reviewer: r.ReviewerName,
			Rating: r.Rating,
			Comment: r.Comment,
			CreatedAt: r.CreatedAt.String(),
			UpdatedAt: r.UpdatedAt.String(),
		})
	}
	return &pb.ListAllReviewsResponse{
		Reviews: response,
	}, nil

}
