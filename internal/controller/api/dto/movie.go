package dto

import (
	"time"

	"github.com/drobyshevv/movie-reservation/internal/models"
)

type UpdateMovieRequest struct {
	Title       *string `json:"title" validate:"omitempty,min=1,max=100"`
	Description *string `json:"description" validate:"omitempty,min=5,max=500"`
	Duration    *int32  `json:"duration" validate:"omitempty,gt=0,lte=1000"`
}

type CreateMovieRequest struct {
	Title       string  `json:"title" validate:"required,max=100"`
	Description *string `json:"description" validate:"omitempty,min=5,max=500"`
	Duration    int32   `json:"duration" validate:"required,numeric,gt=0,lte=1000"`
}

type MovieResponse struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	Duration    int32     `json:"duration"`
	CreatedAt   time.Time `json:"created_at"`
}

type MovieWithGenresResponse struct {
	ID          int64           `json:"id"`
	Title       string          `json:"title"`
	Description *string         `json:"description"`
	Duration    int32           `json:"duration"`
	Genres      []GenreResponse `json:"genres"`
	CreatedAt   time.Time       `json:"created_at"`
}

func (m *MovieResponse) FromModel(movie models.Movie) {
	m.ID = movie.ID
	m.Title = movie.Title
	m.Description = movie.Description
	m.Duration = movie.Duration
	m.CreatedAt = movie.CreatedAt
}

func (m *CreateMovieRequest) ToInput() models.CreateMovieInput {
	return models.CreateMovieInput{
		Title:       m.Title,
		Description: m.Description,
		Duration:    m.Duration,
	}
}

func (m *UpdateMovieRequest) ToInput() models.UpdateMovieInput {
	return models.UpdateMovieInput{
		Title:       m.Title,
		Description: m.Description,
		Duration:    m.Duration,
	}
}

func (m *MovieWithGenresResponse) FromModel(withGenres models.MovieWithGenres) {
	m.ID = withGenres.Movie.ID
	m.Title = withGenres.Movie.Title
	m.Description = withGenres.Movie.Description
	m.Duration = withGenres.Movie.Duration
	m.CreatedAt = withGenres.Movie.CreatedAt
	genres := []GenreResponse{}
	for _, g := range m.Genres {
		genres = append(genres, GenreResponse{
			ID:        g.ID,
			TypeGenre: g.TypeGenre,
		})
	}
	m.Genres = genres
}

func FromModelToListMovies(movies []models.Movie) []MovieResponse {
	resp := []MovieResponse{}
	for _, m := range movies {
		resp = append(resp, MovieResponse{
			ID:          m.ID,
			Title:       m.Title,
			Description: m.Description,
			Duration:    m.Duration,
			CreatedAt:   m.CreatedAt,
		})
	}
	return resp
}

func FromModelToListMoviesWithGenres(movies []models.MovieWithGenres) []MovieWithGenresResponse {
	resp := []MovieWithGenresResponse{}
	for _, m := range movies {
		genres := []GenreResponse{}
		for _, g := range m.Genres {
			genres = append(genres, GenreResponse{
				ID:        g.ID,
				TypeGenre: g.TypeGenre,
			})
		}

		resp = append(resp, MovieWithGenresResponse{
			ID:          m.Movie.ID,
			Title:       m.Movie.Title,
			Description: m.Movie.Description,
			Duration:    m.Movie.Duration,
			Genres:      genres,
			CreatedAt:   m.Movie.CreatedAt,
		})
	}
	return resp
}
