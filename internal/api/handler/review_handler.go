package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/manenim/movie-app/internal/api/dto"
	"github.com/manenim/movie-app/internal/services"
)

type ReviewHandler struct {
    service services.ReviewService
}

func NewReviewHandler(s services.ReviewService) *ReviewHandler {
    return &ReviewHandler{service: s}
}

// 📌 Create a new review
func (h *ReviewHandler) CreateReview(c *gin.Context) {
    var req dto.CreateReviewRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    review, err := h.service.Create(c.Request.Context(), *req.ToDomain())
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, dto.ToReviewResponse(review))
}


// 📌 List all reviews
func (h *ReviewHandler) ListAllReviews(c *gin.Context) {
    reviews, err := h.service.ListReviews(c.Request.Context())
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, dto.ToReviewResponses(reviews))
}
