package user_repository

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

	var userModel UserModel

	if err := row.Scan(&userModel.ID, &userModel.Username, &userModel.DisplayName); err != nil {
		return domain.User{}, core_errors.FromPG(fmt.Errorf("scan error: %w", err))
	}

	userDomain := domain.NewUser(
		userModel.ID,
		userModel.Username,
		userModel.DisplayName,
		"",
		"",
		"",
		nil,
		false,
	)

	return userDomain, nil

}
