package notification_transport

import (
	"encoding/json"
	"fmt"
	"golang-clean-server/internal/core/domain"
	"time"
)

type MessageCreatedEvent struct {
	Type       string    `json:"type"`
	Text       string    `json:"text"`
	OccurredAt time.Time `json:"occurredAt"`
}

func (h *NotificationHandler) SendNotification(body []byte) error {

	var event MessageCreatedEvent

	if err := json.Unmarshal(body, &event); err != nil {
		return fmt.Errorf("unmarshal telegram message: %w", err)
	}

	if event.Type != "message.created" {
		return nil
	}

	notification := domain.Notification{
		Text:      event.Text,
		CreatedAt: event.OccurredAt,
	}

	if err := h.notificationService.SendNotification(notification); err != nil {
		return fmt.Errorf("send notification: %w", err)
	}

	return nil
}
