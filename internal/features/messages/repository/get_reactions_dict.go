package messages_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	"time"
)

func (r *MessagesRepository) GetReactionsDict(ctx context.Context) ([]domain.Reaction, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		SELECT id, name, char
		FROM reactions
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get reactions: %w", err)
	}
	defer rows.Close()

	var reactions []domain.Reaction

	for rows.Next() {
		var r domain.Reaction

		if err := rows.Scan(&r.ID, &r.Name, &r.Char); err != nil {
			return nil, fmt.Errorf("failed to scan roles: %w", err)
		}

		reactions = append(reactions, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return reactions, nil
}
