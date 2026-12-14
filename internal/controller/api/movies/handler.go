package movies

import (
	"context"
	"io"
	"log/slog"

	"github.com/drobyshevv/movie-reservation/internal/models"
	movieuc "github.com/drobyshevv/movie-reservation/internal/usecase/movies"
	"github.com/go-playground/validator/v10"
)

type MovieHandler struct {
	log       *slog.Logger
	usecase   MovieUseCase
	validator *validator.Validate
}

func NewMovieHandler(log *slog.Logger, usecase MovieUseCase, validator *validator.Validate) *MovieHandler {
	return &MovieHandler{
		log:       log,
		usecase:   usecase,
		validator: validator,
	}
}

type MovieUseCase interface {
	List(ctx context.Context) ([]models.MovieWithGenres, error)
	Get(ctx context.Context, id int64) (*models.MovieWithGenres, error)
	Create(ctx context.Context, input models.CreateMovieInput) (*models.Movie, error)
	Update(ctx context.Context, id int64, input models.UpdateMovieInput) (*models.Movie, error)
	Delete(ctx context.Context, id int64) error

	CreateMovieGenre(ctx context.Context, movieID int64, genreID int64) error
	DeleteMovieGenre(ctx context.Context, movieID int64, genreID int64) error

	GetPoster(ctx context.Context, id int64) (*movieuc.File, error)
	PutPoster(ctx context.Context, id int64, file io.ReadSeeker, size int64) error
	DeletePoster(ctx context.Context, id int64) error
}
