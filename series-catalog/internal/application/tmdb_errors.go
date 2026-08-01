package application

import (
	"errors"
	"net/http"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
)

// isTmdbNotFound reports whether err is a TMDB 404 (resource removed from the
// source). Any other status (429, 5xx, timeout) is a temporary failure and
// must never be treated as an orphan.
func isTmdbNotFound(err error) bool {
	var apiErr *ports.TmdbApiError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}
