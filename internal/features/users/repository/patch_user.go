package users_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *UsersRepository) PatchUser(ctx context.Context, user domain.User) (domain.User, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		UPDATE users 
		SET username=$1, display_name=$2
		WHERE id=$3
		RETURNING id, username, display_name;
	`

	row := r.pool.QueryRow(ctx, query, user.Username, user.DisplayName, user.ID)

	var id string
	var username string
	var displayName string

	if err := row.Scan(&id, &username, &displayName); err != nil {
		return domain.User{}, core_errors.FromPG(fmt.Errorf("scan error: %w", err))
	}

	userDomain := domain.NewUser(
		id,
		username,
		displayName,
		"",
		nil,
		false,
	)

	return userDomain, nil

}
