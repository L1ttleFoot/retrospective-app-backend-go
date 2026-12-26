package main

import (
	"context"
	"fmt"
	core_kafka "golang-clean-server/internal/core/kafka"
	core_logger "golang-clean-server/internal/core/logger"
	core_telegram "golang-clean-server/internal/core/telegram"
	notification_repository "golang-clean-server/internal/features/notification/repository"
	notification_service "golang-clean-server/internal/features/notification/service"
	notification_transport "golang-clean-server/internal/features/notification/transport"

	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/segmentio/kafka-go"
)

var timeZone = time.UTC

func main() {

	time.Local = timeZone

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())

	if err != nil {
		fmt.Println("failed to init logger: ", err)
		os.Exit(1)
	}

	logger.Debug("app time zone", zap.Any("zone", timeZone))

	logger.Debug("starting app")

	tgConfig := core_telegram.NewConfigMust()

	notificationRepository := notification_repository.NewNotificationRepository(tgConfig)
	notificationService := notification_service.NewNotificationService(notificationRepository)
	notificationHandler := notification_transport.NewNotificationHandler(notificationService)

	kafkaConfig := core_kafka.NewConfigMust()

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     kafkaConfig.Brokers,
		GroupID:     "notification",
		Topic:       "board-events",
		StartOffset: kafka.LastOffset,
	})
	defer reader.Close()

	logger.Info("notification started")

	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			logger.Error("fetch message", zap.Error(err))
			continue
		}

		if err := notificationHandler.SendNotification(msg.Value); err != nil {
			logger.Error("telegram send failed", zap.Error(err))
		}

		if err := reader.CommitMessages(ctx, msg); err != nil {
			logger.Error("commit offset", zap.Error(err))
		}
	}
}
