package messages_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
)

func (s *MessagesService) CreateMessage(ctx context.Context, message domain.Message) (domain.Message, error) {

	if err := message.ValidateMessage(); err != nil {
		return domain.Message{}, fmt.Errorf("validate message: %w", err)
	}

	if err := s.SectionLockStatus(ctx, message.SectionID); err != nil {
		return domain.Message{}, err
	}

	message, err := s.messagesRepository.CreateMessageWithOutbox(ctx, message)
	if err != nil {
		return domain.Message{}, fmt.Errorf("create message: %w", err)
	}

	s.publishMessageEvent(ctx, "message.created", messageEvent{SectionID: message.SectionID})

	return message, nil
}
