package templates_repository

import (
	"golang-clean-server/db"
	repository_pool "golang-clean-server/internal/core/repository/pool"
)

type TemplatesRepository struct {
	pool repository_pool.Pool
	q    *db.Queries
}

func NewTemplatesRepository(pool repository_pool.Pool) *TemplatesRepository {
	return &TemplatesRepository{
		pool: pool,
		q:    db.New(pool),
	}
}
