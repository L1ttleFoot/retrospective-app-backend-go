package user_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *UsersRepository) GetUserByUsername(ctx context.Context, username string) (domain.User, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		SELECT u.id, u.display_name, u.password, u.is_guest,
			COALESCE(array_agg(r.role ORDER BY r.role) FILTER (WHERE r.role IS NOT NULL), '{}') AS roles
		FROM users u
		LEFT JOIN user_roles ur ON ur.user_id = u.id
		LEFT JOIN roles r ON r.id = ur.role_id
		WHERE u.username = $1
		GROUP BY u.id, u.password;
	`

	row := r.pool.QueryRow(ctx, query, username)

	var userModel UserModel
	var roles []string

	if err := row.Scan(&userModel.ID, &userModel.DisplayName, &userModel.Password, &userModel.IsGuest, &roles); err != nil {
		return domain.User{}, core_errors.FromPG(fmt.Errorf("scan error: %w", err))
	}

	userDomain := domain.NewUser(
		userModel.ID,
		username,
		userModel.DisplayName,
		userModel.Password,
		"",
		"",
		roles,
		userModel.IsGuest,
	)

	return userDomain, nil
}
