package messages_service

import (
	"context"
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
)

func (s *MessagesService) SectionLockStatus(ctx context.Context, sectionId string) error {
	locked, err := s.messagesRepository.IsSectionLocked(ctx, sectionId)
	if err != nil {
		return fmt.Errorf("check board lock: %w", err)
	}

	if locked {
		return fmt.Errorf("%w: доска заблокирована, изменять сообщения нельзя", core_errors.ErrForbidden)
	}

	return nil
}
