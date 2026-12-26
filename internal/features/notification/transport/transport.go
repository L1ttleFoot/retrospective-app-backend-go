package notification_transport

import "golang-clean-server/internal/core/domain"

type NotificationHandler struct {
	notificationService NotificationService
}

type NotificationService interface {
	SendNotification(notification domain.Notification) error
}

func NewNotificationHandler(notificationService NotificationService) *NotificationHandler {
	return &NotificationHandler{notificationService: notificationService}
}
