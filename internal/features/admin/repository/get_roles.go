package admin_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	"time"
)

func (r *AdminRepository) GetRoles(ctx context.Context) ([]domain.Role, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
	SELECT  r.id, r.role, count(user_id) AS users_count
	FROM roles r
	LEFT JOIN user_roles ur ON r.id = ur.role_id
	GROUP BY r.id, r.role
	ORDER BY r.id
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query roles: %w", err)
	}
	defer rows.Close()

	var roles []domain.Role

	for rows.Next() {

		var r domain.Role

		if err := rows.Scan(&r.ID, &r.Role, &r.UsersCount); err != nil {
			return nil, fmt.Errorf("failed to scan role: %w", err)
		}

		roles = append(roles, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return roles, nil
}
