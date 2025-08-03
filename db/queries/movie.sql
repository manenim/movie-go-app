-- name: CreateMovie :one
INSERT INTO movies (
  id,
  title, 
  genre,
  release_year
) VALUES (
  $1, $2, $3, $4
)
RETURNING *;

-- name: GetMovie :one
SELECT * FROM movies
WHERE id = $1;

-- name: ListMovies :many
SELECT * FROM movies
ORDER BY id;


