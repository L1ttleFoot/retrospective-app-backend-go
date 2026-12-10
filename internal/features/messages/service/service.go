package messages_service

import (
	"context"
	"golang-clean-server/internal/core/domain"
)

type MessagesService struct {
	messagesRepository MessagesRepository
	rmqPublisher       MessageEventPublisher
	eventBroadcaster   EventBroadcaster
}

type MessageEventPublisher interface {
	PublishMessageCreated(ctx context.Context, queue string, msg domain.Message) error
}

type EventBroadcaster interface {
	Publish(boardID, eventType string, payload any) error
}

type MessagesRepository interface {
	CreateMessage(ctx context.Context, message domain.Message) (domain.Message, error)
	CreateMessageWithOutbox(ctx context.Context, message domain.Message) (domain.Message, error)
	GetMessageById(ctx context.Context, messageId string) (domain.Message, error)
	GetBoardIdBySectionId(ctx context.Context, sectionId string) (string, error)
	IsSectionLocked(ctx context.Context, sectionId string) (bool, error)
	PatchMessage(ctx context.Context, message domain.Message) (domain.Message, error)
	DeleteMessage(ctx context.Context, messageId string) error
	PinMessage(ctx context.Context, messageId string) error
	UnpinMessage(ctx context.Context, messageId string) error
	SetReaction(ctx context.Context, reactionName, messageId, authorId string) error
}

func NewMessagesService(
	messagesRepository MessagesRepository,
	rmqPublisher MessageEventPublisher,
	eventBroadcaster EventBroadcaster,
) *MessagesService {
	return &MessagesService{
		messagesRepository: messagesRepository,
		rmqPublisher:       rmqPublisher,
		eventBroadcaster:   eventBroadcaster,
	}
}
