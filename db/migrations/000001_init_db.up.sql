CREATE TABLE "movies" (
  "id" uuid PRIMARY KEY,
  "title" text NOT NULL,
  "genre" text NOT NULL,
  "release_year" int NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "reviews" (
  "id" uuid PRIMARY KEY,
  "movie_id" uuid NOT NULL,
  "reviewer_name" text NOT NULL,
  "rating" int NOT NULL,
  "comment" text NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE INDEX ON "reviews" ("rating");

CREATE INDEX ON "reviews" ("movie_id");

ALTER TABLE "reviews" ADD FOREIGN KEY ("movie_id") REFERENCES "movies" ("id") ON DELETE CASCADE ON UPDATE NO ACTION;