package messages_service

import (
	"context"
	"fmt"
)

func (s *MessagesService) PinMessage(ctx context.Context, messageId, userId string) error {

	message, err := s.messagesRepository.GetMessageById(ctx, messageId)
	if err != nil {
		return fmt.Errorf("get message by id: %w", err)
	}

	if err := s.SectionLockStatus(ctx, message.SectionID); err != nil {
		return err
	}

	if err := s.CheckPermission(ctx, message, userId, false); err != nil {
		return err
	}

	if err := s.messagesRepository.PinMessage(ctx, messageId); err != nil {
		return fmt.Errorf("pin message :%w", err)
	}

	s.publishMessageEvent(ctx, "message.created", messageEvent{SectionID: message.SectionID})

	return nil
}

func (s *MessagesService) UnpinMessage(ctx context.Context, messageId, userId string) error {

	message, err := s.messagesRepository.GetMessageById(ctx, messageId)
	if err != nil {
		return fmt.Errorf("get message by id: %w", err)
	}

	if err := s.SectionLockStatus(ctx, message.SectionID); err != nil {
		return err
	}

	if err := s.CheckPermission(ctx, message, userId, false); err != nil {
		return err
	}

	if err := s.messagesRepository.UnpinMessage(ctx, messageId); err != nil {
		return fmt.Errorf("unpin message :%w", err)
	}

	s.publishMessageEvent(ctx, "message.created", messageEvent{SectionID: message.SectionID})

	return nil
}
