package user_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *UsersRepository) GetOrCreateByTelegramID(ctx context.Context, tgId int64, firstName string) (domain.User, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	insertQuery := `
	WITH new_user AS (
		INSERT INTO users (username, telegram_id, display_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (telegram_id) DO NOTHING
		RETURNING id
	)
	INSERT INTO user_roles (user_id, role_id)
	SELECT new_user.id, roles.id
	FROM new_user
	JOIN roles ON roles.role = 'USER';
	`

	if _, err := r.pool.Exec(ctx, insertQuery, fmt.Sprintf("tg_%d", tgId), tgId, firstName); err != nil {
		return domain.User{}, core_errors.FromPG(fmt.Errorf("create telegram user: %w", err))
	}

	selectQuery := `
	SELECT u.id, u.username, u.display_name,
		COALESCE(array_agg(r.role ORDER BY r.role) FILTER (WHERE r.role IS NOT NULL), '{}') AS roles
	FROM users u
	LEFT JOIN user_roles ur ON ur.user_id = u.id
	LEFT JOIN roles r ON r.id = ur.role_id
	WHERE u.telegram_id = $1
	GROUP BY u.id, u.username, u.display_name;
	`

	var userModel UserModel
	var roles []string

	if err := r.pool.QueryRow(ctx, selectQuery, tgId).Scan(&userModel.ID, &userModel.Username, &userModel.DisplayName, &roles); err != nil {
		return domain.User{}, core_errors.FromPG(fmt.Errorf("scan error: %w", err))
	}

	telegramID := tgId
	userDomain := domain.NewUser(
		userModel.ID,
		userModel.Username,
		userModel.DisplayName,
		"",
		"",
		"",
		roles,
		false,
	)
	userDomain.TelegramID = &telegramID

	return userDomain, nil
}
