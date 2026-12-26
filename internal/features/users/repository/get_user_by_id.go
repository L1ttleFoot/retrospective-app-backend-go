package users_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *UsersRepository) GetUser(ctx context.Context, userId string) (domain.User, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		SELECT COALESCE(u.username, ''), u.display_name, u.is_guest,
			COALESCE(array_agg(r.role ORDER BY r.role) FILTER (WHERE r.role IS NOT NULL), '{}') AS roles
		FROM users u
		LEFT JOIN user_roles ur ON ur.user_id = u.id
		LEFT JOIN roles r ON r.id = ur.role_id
		WHERE u.id = $1
		GROUP BY u.id, u.username;
	`

	row := r.pool.QueryRow(ctx, query, userId)

	var username string
	var displayName string
	var isGuest bool
	var roles []string

	if err := row.Scan(&username, &displayName, &isGuest, &roles); err != nil {
		return domain.User{}, core_errors.FromPG(fmt.Errorf("user with id=%s: %w", userId, err))
	}

	userDomain := domain.NewUser(
		userId,
		username,
		displayName,
		"",
		roles,
		isGuest,
	)

	return userDomain, nil
}
