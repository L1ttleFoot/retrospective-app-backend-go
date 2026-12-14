package notification_transport

import (
	"errors"
	"testing"
	"time"

	"golang-clean-server/internal/core/domain"

	"github.com/stretchr/testify/require"
)

type fakeTelegramService struct {
	sent []domain.Notification
}

func (f *fakeTelegramService) SendNotification(notification domain.Notification) error {
	f.sent = append(f.sent, notification)
	return nil
}

func TestSendNotification_SendsMessageCreated(t *testing.T) {
	tg := &fakeTelegramService{}
	handler := NewTelegramHandler(tg)

	err := handler.SendNotification([]byte(`{"type":"message.created","messageId":"m-1","text":"привет","occurredAt":"2026-12-13T10:00:00Z"}`))

	require.NoError(t, err)
	require.Len(t, tg.sent, 1)
	require.Equal(t, "привет", tg.sent[0].Text)
	require.True(t, tg.sent[0].CreatedAt.Equal(time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)))
}

func TestSendNotification_SkipsOtherTypes(t *testing.T) {
	tg := &fakeTelegramService{}
	handler := NewTelegramHandler(tg)

	err := handler.SendNotification([]byte(`{"type":"message.updated","messageId":"m-1","text":"x"}`))

	require.NoError(t, err)
	require.Empty(t, tg.sent)
}

type failingTelegramService struct{}

func (failingTelegramService) SendNotification(domain.Notification) error {
	return errors.New("telegram down")
}

func TestSendNotification_ReturnsTelegramError(t *testing.T) {
	handler := NewTelegramHandler(failingTelegramService{})

	err := handler.SendNotification([]byte(`{"type":"message.created","messageId":"m-1","text":"x","occurredAt":"2026-12-13T10:00:00Z"}`))

	require.Error(t, err)
}

func TestSendNotification_InvalidJSON(t *testing.T) {
	tg := &fakeTelegramService{}
	handler := NewTelegramHandler(tg)

	err := handler.SendNotification([]byte(`not-json`))

	require.Error(t, err)
	require.Empty(t, tg.sent)
}
