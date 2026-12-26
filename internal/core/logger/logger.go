package core_logger

import (
	"context"
	"fmt"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	*zap.Logger
}

type ctxKeyLog string

const logKey ctxKeyLog = "log"

func NewLogger(config Config) (*Logger, error) {

	zapLvl := zap.NewAtomicLevel()
	if err := zapLvl.UnmarshalText([]byte(config.Level)); err != nil {
		return nil, fmt.Errorf("unmarshal log level: %w", err)
	}

	zapConfig := zap.NewDevelopmentEncoderConfig()
	zapConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02T15:04:05.000000")
	zapConfig.ConsoleSeparator = "  |  "

	zapEncoder := zapcore.NewConsoleEncoder(zapConfig)

	core := zapcore.NewTee(zapcore.NewCore(zapEncoder, zapcore.AddSync(os.Stdout), zapLvl))

	zapLogger := zap.New(core, zap.AddCaller())

	return &Logger{Logger: zapLogger}, nil
}

func FromContext(ctx context.Context) *Logger {
	log, ok := ctx.Value(logKey).(*Logger)
	if !ok {
		panic("no logger in context")
	}

	return log
}

func ToContext(ctx context.Context, l *Logger) context.Context {

	return context.WithValue(ctx, logKey, l)
}

func (l *Logger) With(field ...zap.Field) *Logger {
	return &Logger{
		Logger: l.Logger.With(field...),
	}
}
