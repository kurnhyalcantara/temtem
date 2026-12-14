package repository

import (
	"database/sql"
	"log/slog"

	"github.com/kurnhyalcantara/kingler/pkg/errcatalog"
)

// NewErrorCatalog returns the response code catalog backed by this service's
// own database: rc_feature (by rc and type), then rc_general (by rc), as
// defined by the shared table convention. It resolves error codes and the
// success code "00". It is an outbound dependency like
// any other repository, so it lives here rather than in the usecase.
func NewErrorCatalog(db *sql.DB, log *slog.Logger) (errcatalog.Catalog, error) {
	return errcatalog.NewSQL(&errcatalog.SQLConfig{
		DB:     db, // PostgreSQL: default $1 placeholders
		Logger: log,
	})
}
