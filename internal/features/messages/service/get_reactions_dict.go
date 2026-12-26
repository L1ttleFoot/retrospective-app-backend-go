package messages_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
)

func (s *MessagesService) GetReactionsDict(ctx context.Context) ([]domain.Reaction, error) {

	reactionDomains, err := s.messagesRepository.GetReactionsDict(ctx)
	if err != nil {
		return nil, fmt.Errorf("get reactions dict: %w", err)
	}

	return reactionDomains, nil
}
