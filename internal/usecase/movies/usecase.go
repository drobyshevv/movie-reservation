package movies

import (
	"context"
	"io"

	"github.com/drobyshevv/movie-reservation/internal/models"
	"github.com/google/uuid"
)

type MovieUseCase struct {
	repository MovieRepository
	storage    MovieStorage
}

func NewMovieUseCase(repository MovieRepository, storage MovieStorage) *MovieUseCase {
	return &MovieUseCase{
		repository: repository,
		storage:    storage,
	}
}

type MovieRepository interface {
	List(ctx context.Context) ([]models.MovieWithGenres, error)
	Get(ctx context.Context, id int64) (*models.MovieWithGenres, error)
	Create(ctx context.Context, movie models.CreateMovieInput) (*models.Movie, error)
	Update(ctx context.Context, id int64, updateFn func(*models.Movie) error) (*models.Movie, error)
	Delete(ctx context.Context, id int64) error

	CreateMovieGenre(ctx context.Context, movieID int64, genreID int64) error
	DeleteMovieGenre(ctx context.Context, movieID int64, genreID int64) error

	GetPosterID(ctx context.Context, id int64) (uuid.UUID, error)
	PutPosterID(ctx context.Context, id int64, posterID uuid.UUID) error
	ClearPosterID(ctx context.Context, id int64, posterID uuid.UUID) error
}

type MovieStorage interface {
	PutPoster(ctx context.Context, file io.ReadSeeker, size int64, contentType string) (uuid.UUID, error)
	GetPoster(ctx context.Context, id uuid.UUID) (*File, error)
	DeletePoster(ctx context.Context, id uuid.UUID) error
}
