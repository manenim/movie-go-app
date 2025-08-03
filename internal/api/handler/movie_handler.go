package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/manenim/movie-app/internal/api/dto"
	"github.com/manenim/movie-app/internal/services"
)

type MovieHandler struct {
	service services.MovieService
}

func NewMovieHandler(s services.MovieService) *MovieHandler {
	return &MovieHandler{service: s}
}

func (h *MovieHandler) Create(ctx *gin.Context) {
	var req dto.CreateMovieRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": error.Error(err)})
		return
	}

	createdMovie, err := h.service.Create(ctx, *req.ToDomain())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": error.Error(err)})
	}

	movie := dto.ToMovieResponse(createdMovie)

	ctx.JSON(http.StatusCreated, movie)

}

func (h *MovieHandler) GetMovie(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	movie, err := h.service.GetMovie(ctx.Request.Context(), id)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": error.Error(err)})
	}

	result := dto.ToMovieResponse(movie)

	ctx.JSON(http.StatusCreated, result)
	
}


func (h *MovieHandler) ListMovies(ctx *gin.Context) {
	movies, err := h.service.ListMovies(ctx.Request.Context())
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    ctx.JSON(http.StatusOK, dto.ToMovieResponses(movies))
}