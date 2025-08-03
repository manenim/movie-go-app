package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/manenim/movie-app/internal/db/sqlc"
	"github.com/manenim/movie-app/internal/repository"
	"github.com/manenim/movie-app/internal/server"
	"github.com/manenim/movie-app/internal/services"
)

func main() {
	conn, err := pgxpool.New(context.Background(), "postgresql://mani:agoodpassword@localhost:5432/movie_app?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	q := db.New(conn)

	// ✅ Register everything
	repos := repository.NewRepositories(q)
	services := services.NewServices(repos)

	// ---- FOR GIN SERVER --------

	// handlers := handler.NewHandlers(services)

	// r := gin.Default()
	// router.SetupRoutes(r, handlers) // Pass a single struct

	// r.Run(":8080")

		// ---- FOR GIN SERVER --------

	grpcServ := server.NewGRPCServer(services)

	if err := grpcServ.Start(":50051"); err != nil {
		log.Fatal("failed to start grpc server:", err)
	}

}
