package users_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *UsersRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
	WITH new_user AS (
		INSERT INTO users (username, password)
		VALUES ($1, $2)
		RETURNING id, is_guest
	),
	_ AS (
		INSERT INTO user_roles (user_id, role_id)
		SELECT new_user.id, roles.id
		FROM new_user
		JOIN roles ON roles.role = 'USER'
	)
	SELECT id, is_guest FROM new_user;
	`

	row := r.pool.QueryRow(ctx, query, user.Username, user.Password)

	var id string
	var isGuest bool

	if err := row.Scan(&id, &isGuest); err != nil {
		return domain.User{}, core_errors.FromPG(fmt.Errorf("user scan error: %w", err))
	}

	userDomain := domain.NewUser(
		id,
		user.Username,
		user.DisplayName,
		"",
		[]string{"USER"},
		isGuest,
	)

	return userDomain, nil
}
