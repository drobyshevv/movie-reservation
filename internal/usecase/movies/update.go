package movies

import (
	"context"
	"fmt"

	errs "github.com/drobyshevv/movie-reservation/internal/errors"
	"github.com/drobyshevv/movie-reservation/internal/models"
)

func (u *MovieUseCase) Update(ctx context.Context, id int64, input models.UpdateMovieInput) (*models.Movie, error) {
	const op = "usecase.movie.Update"

	movieOutput, err := u.repository.Update(ctx, id, func(m *models.Movie) error {
		if input.Title != nil {
			if *input.Title != "" {
				m.Title = *input.Title
			} else {
				return fmt.Errorf("%s: %w", op, errs.ErrEmptyMovieTitle)
			}
		}

		if input.Description != nil {
			m.Description = input.Description
		}

		if input.Duration != nil {
			if *input.Duration >= 0 {
				m.Duration = *input.Duration
			} else {
				return fmt.Errorf("%s: %w", op, errs.ErrInvalidMovieDuration)
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return movieOutput, nil
}
