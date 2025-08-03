-- name: CreateReview :one
INSERT INTO reviews (
  movie_id, 
  reviewer_name,
  rating, 
  comment
) VALUES (
  $1, $2, $3, $4
)
RETURNING *;

-- name: ListReviews :many
SELECT * FROM reviews
ORDER BY id;


