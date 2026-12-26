package admin_repository

import repository_pool "golang-clean-server/internal/core/repository/pool"

type AdminRepository struct {
	pool repository_pool.Pool
}

func NewAdminRepository(pool repository_pool.Pool) *AdminRepository {
	return &AdminRepository{
		pool: pool,
	}
}
