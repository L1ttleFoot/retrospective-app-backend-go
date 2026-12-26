package admin_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	"time"
)

func (r *AdminRepository) GetUsers(ctx context.Context) ([]domain.User, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		SELECT 
			u.id,
			COALESCE(u.username, '') AS username, 
			COALESCE(u.display_name, '') AS display_name,
			u.is_guest,
			COALESCE(
				JSONB_AGG(r.role ORDER BY r.id) FILTER (WHERE r.role IS NOT NULL), 
				'[]'::jsonb
			) AS roles
		FROM users u
		LEFT JOIN user_roles ur ON u.id = ur.user_id
		LEFT JOIN roles r ON r.id = ur.role_id
		GROUP BY u.id, u.username, u.display_name
		ORDER BY u.created_at;
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get reactions: %w", err)
	}
	defer rows.Close()

	var users []domain.User

	for rows.Next() {
		var u domain.User

		if err := rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.IsGuest, &u.Roles); err != nil {
			return nil, fmt.Errorf("failed to scan roles: %w", err)
		}

		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return users, nil
}
