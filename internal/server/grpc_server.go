package server

import (
	"log"
	"net"

	"github.com/manenim/movie-app/internal/grpc/movie"
	review "github.com/manenim/movie-app/internal/grpc/rating"
	"github.com/manenim/movie-app/internal/services"
	"github.com/manenim/movie-app/pb"
	"google.golang.org/grpc"
)

type GRPCServer struct {
	grpcServer *grpc.Server
	services  *services.Services
}

func NewGRPCServer(svcs *services.Services) *GRPCServer {
	s := grpc.NewServer()
	server := &GRPCServer{
		grpcServer: s,
		services: svcs,
	}

	pb.RegisterMovieServiceServer(s, movie.NewMovieGRPCHandler(svcs.Movie))
	pb.RegisterReviewServiceServer(s, review.NewReviewGRPCHandler(svcs.Review))

	return server
}

func (s *GRPCServer) Start(address string) error {
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	log.Printf("grpc server is running on port %s", address)
	return s.grpcServer.Serve(lis)
}