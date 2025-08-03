package movie

import (
	"context"

	"github.com/google/uuid"
	"github.com/manenim/movie-app/internal/services"
	"github.com/manenim/movie-app/pb"
)

type MovieGRPCHandler struct {
	service services.MovieService
	pb.UnimplementedMovieServiceServer
}

func NewMovieGRPCHandler(s services.MovieService) *MovieGRPCHandler {
	return &MovieGRPCHandler{service: s}
}

func (h *MovieGRPCHandler) CreateMovie(ctx context.Context, req *pb.CreateMovieRequest) (*pb.Movie, error) {
	movie, err := h.service.Create(ctx, *ToMovieDomain(req));
	if err != nil {
		return nil, err
	}
	return ToMovieProto(&movie), nil
}


func (h *MovieGRPCHandler) GetMovie(ctx context.Context, req *pb.GetMovieRequest) (*pb.Movie, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, err
	}
	movie, err := h.service.GetMovie(ctx, id)
	if err != nil {
		return nil, err
	}
	return ToMovieProto(&movie), nil
}


func (h *MovieGRPCHandler) ListMovies(ctx context.Context, req *pb.ListMoviesRequest) (*pb.ListMoviesResponse, error) {
	movies, err := h.service.ListMovies(ctx);

	if err != nil {
		return nil, err
	}

	result := make([]*pb.Movie, 0, len(movies))
	for _, m := range movies {
		result = append(result, &pb.Movie{
			Id:          m.ID.String(),
            Title:       m.Title,
            Genre:       m.Genre,
            ReleaseYear: m.ReleaseYear,
            CreatedAt: m.CreatedAt.String(),
			UpdatedAt: m.UpdatedAt.String(),
		})
	}

	return &pb.ListMoviesResponse{Movies: result}, nil
}
