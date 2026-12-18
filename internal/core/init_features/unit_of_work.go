package core_init_features

import (
	"context"
	"fmt"
	repository_cache "golang-clean-server/internal/core/repository/cache"
	repository_pool "golang-clean-server/internal/core/repository/pool"
	boards_repository "golang-clean-server/internal/features/boards/repository"
	boards_service "golang-clean-server/internal/features/boards/service"
	sections_repository "golang-clean-server/internal/features/sections/repository"
)

type unitOfWork struct {
	pool  repository_pool.Pool
	cache repository_cache.Cache
}

func NewUnitOfWork(pool repository_pool.Pool, cache repository_cache.Cache) *unitOfWork {
	return &unitOfWork{pool: pool, cache: cache}
}

func (u *unitOfWork) WithinTx(
	ctx context.Context,
	fn func(ctx context.Context, repos boards_service.Repositories) error,
) error {
	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	boardsRepo := boards_repository.NewBoardsRepository(tx, u.cache)
	sectionsRepo := sections_repository.NewSectionsRepository(tx)

	if err := fn(ctx, boards_service.Repositories{Boards: boardsRepo, Sections: sectionsRepo}); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}
