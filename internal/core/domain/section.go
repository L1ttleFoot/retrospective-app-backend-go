package domain

import (
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"strings"
	"time"
)

type Section struct {
	ID        string
	Title     string
	Color     string
	BoardID   string
	CreatedAt time.Time
}

func NewSection(
	id string,
	title string,
	color string,
	boardId string,
	createdAt time.Time,
) Section {

	return Section{
		ID:        id,
		Title:     title,
		Color:     color,
		BoardID:   boardId,
		CreatedAt: createdAt,
	}
}

func (s *Section) Validate() error {
	return validateSection(s.Title, s.Color)
}

func (s *Section) Update(title, color string) error {
	if err := validateSection(title, color); err != nil {
		return err
	}
	s.Title, s.Color = title, color
	return nil
}

func validateSection(title, color string) error {
	if strings.TrimSpace(title) == "" || strings.TrimSpace(color) == "" {
		return fmt.Errorf("%w: section title and color cannot be empty", core_errors.ErrInvalidArgument)
	}
	return nil
}
