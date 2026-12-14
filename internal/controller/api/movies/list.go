package movies

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/drobyshevv/movie-reservation/internal/controller/api/dto"
	"github.com/drobyshevv/movie-reservation/internal/controller/api/response"
)

func (h *MovieHandler) List(w http.ResponseWriter, r *http.Request) {
	const op = "http.movies.List"
	log := h.log.With(slog.String("op", op))

	result, err := h.usecase.List(r.Context())
	if err != nil {
		log.Error("failed to get movies", "err", err)
		response.WriteError(w, "internal_error", "Failed to get movies", http.StatusInternalServerError, "")
		return
	}

	resp := dto.FromModelToListMoviesWithGenres(result)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Error("failed to encode response", "err", err)
	}
}
