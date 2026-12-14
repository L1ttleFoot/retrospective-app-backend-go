package messages_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
)

func (s *MessagesService) authorizeMessage(ctx context.Context, message domain.Message, userId string, authorAllowed bool) error {
	if authorAllowed && message.AuthorID == userId {
		return nil
	}

	ownerId, err := s.messagesRepository.GetBoardOwnerIdBySectionId(ctx, message.SectionID)
	if err != nil {
		return fmt.Errorf("get board owner: %w", err)
	}

	if ownerId != userId {
		return fmt.Errorf("%w: нет прав на изменение сообщения", core_errors.ErrForbidden)
	}

	return nil
}
