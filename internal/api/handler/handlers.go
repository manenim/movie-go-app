package handler

import "github.com/manenim/movie-app/internal/services"


type Handlers struct {
	Movie *MovieHandler
	Review    *ReviewHandler
	// Add more handlers here
}

func NewHandlers(svcs *services.Services) *Handlers {
	return &Handlers{
		Movie: NewMovieHandler(svcs.Movie),
		Review:    NewReviewHandler(svcs.Review),
	}
}
