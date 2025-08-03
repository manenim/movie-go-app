package router

import (
	"github.com/gin-gonic/gin"
	"github.com/manenim/movie-app/internal/api/handler"
)

func SetupRoutes(r *gin.Engine, h *handler.Handlers) {
	api := r.Group("/api")

	projects := api.Group("/movies")
	{
		projects.POST("/", h.Movie.Create)
		projects.GET("/:id", h.Movie.GetMovie)
		projects.GET("/", h.Movie.ListMovies)
	}

	tasks := api.Group("/tasks")
	{
		tasks.POST("/", h.Review.CreateReview)
		tasks.GET("/", h.Review.ListAllReviews)
		// add Update, Delete, ListByProject
	}
}
