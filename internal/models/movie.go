package models

import (
	"time"
)

type CreateMovieInput struct {
	Title       string
	Description *string
	Duration    int32
}

type UpdateMovieInput struct {
	Title       *string
	Description *string
	Duration    *int32
}

type MovieWithGenres struct {
	Movie  Movie
	Genres []Genre
}

type Movie struct {
	ID          int64
	Title       string
	Description *string
	Duration    int32
	CreatedAt   time.Time
}
