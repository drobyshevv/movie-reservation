package movies

import (
	"context"
	"fmt"

	"github.com/drobyshevv/movie-reservation/internal/models"
)

func (u *MovieUseCase) Create(ctx context.Context, input models.CreateMovieInput) (*models.Movie, error) {
	const op = "usecase.movie.Create"

	movieOutput, err := u.repository.Create(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return movieOutput, nil
}
