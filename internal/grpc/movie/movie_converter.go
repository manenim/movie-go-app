package movie

import (
	"github.com/google/uuid"
	"github.com/manenim/movie-app/internal/domain"
	"github.com/manenim/movie-app/pb"
)

func ToMovieDomain(req *pb.CreateMovieRequest) *domain.Movie {
	return &domain.Movie{
		ID: uuid.Nil,
		Title: req.Title,
		Genre: req.Genre,
		ReleaseYear: req.ReleaseYear,
	}
}

func ToMovieProto(m *domain.Movie) *pb.Movie {
	return &pb.Movie{
		Id: m.ID.String(),
		Title: m.Title,
		Genre: m.Genre,
		ReleaseYear: m.ReleaseYear,
		CreatedAt: m.CreatedAt.String(),
		UpdatedAt: m.UpdatedAt.String(),
	}
}