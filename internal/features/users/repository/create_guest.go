package users_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *UsersRepository) CreateGuest(ctx context.Context, displayName string) (domain.User, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
	WITH new_user AS (
		INSERT INTO users (display_name, is_guest)
		VALUES ($1, TRUE)
		RETURNING id, display_name
	),
	_ AS (
		INSERT INTO user_roles (user_id, role_id)
		SELECT new_user.id, roles.id
		FROM new_user
		JOIN roles ON roles.role = 'USER'
	)
	SELECT id, display_name FROM new_user;
	`

	var userDomain domain.User

	row := r.pool.QueryRow(ctx, query, displayName)

	if err := row.Scan(&userDomain.ID, &userDomain.DisplayName); err != nil {
		return domain.User{}, core_errors.FromPG(fmt.Errorf("user scan error: %w", err))
	}

	userDomain.Roles = []string{"USER"}
	userDomain.IsGuest = true

	return userDomain, nil
}
