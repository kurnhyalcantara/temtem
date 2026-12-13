package repository

import (
	"database/sql"
	"log/slog"

	"github.com/kurnhyalcantara/kingler/pkg/errcatalog"
)

// NewErrorCatalog returns the error catalog backed by this service's own
// database: error_feature (by rc and type), then error_general (by rc), as
// defined by the shared table convention. It is an outbound dependency like
// any other repository, so it lives here rather than in the usecase.
func NewErrorCatalog(db *sql.DB, log *slog.Logger) (errcatalog.Catalog, error) {
	return errcatalog.NewSQL(&errcatalog.SQLConfig{
		DB:     db, // PostgreSQL: default $1 placeholders
		Logger: log,
	})
}
