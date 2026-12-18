package domain

import (
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"strings"
	"time"
)

type Board struct {
	ID        string
	Title     string
	OwnerID   string
	CreatedAt time.Time
	IsLocked  bool
}

func NewBoard(
	id string,
	title string,
	ownerId string,
	createdAt time.Time,
) Board {
	return Board{
		ID:        id,
		Title:     title,
		OwnerID:   ownerId,
		CreatedAt: createdAt,
	}
}

func (b *Board) ValidateBoard() error {

	if err := validateBoard(b.Title); err != nil {
		return fmt.Errorf("%w: board title cannot be empty", core_errors.ErrInvalidArgument)
	}

	return nil
}

func (b *Board) Rename(title string) error {

	if err := validateBoard(title); err != nil {
		return fmt.Errorf("%w: board title cannot be empty", core_errors.ErrInvalidArgument)
	}

	b.Title = title

	return nil
}

func validateBoard(title string) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("%w: board title cannot be empty", core_errors.ErrInvalidArgument)
	}
	return nil
}
