package admin_repository

import (
	"context"
	"fmt"
	"time"
)

func (r *AdminRepository) GetUserRoles(ctx context.Context, userId string) ([]string, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
	select r.role from users u
	join user_roles ur on ur.user_id = u.id
	join roles r on r.id = ur.role_id
	WHERE u.id = $1
	`

	rows, err := r.pool.Query(ctx, query, userId)
	if err != nil {
		return nil, fmt.Errorf("failed to query user roles: %w", err)
	}
	defer rows.Close()

	var userRoles []string

	for rows.Next() {
		var userRole string

		if err := rows.Scan(&userRole); err != nil {
			return nil, fmt.Errorf("failed to scan user roles error: %w", err)
		}

		userRoles = append(userRoles, userRole)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return userRoles, nil
}
