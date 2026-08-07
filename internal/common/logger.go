package logger

import (
	"PulseBrief/internal/common/requestmeta"
	"context"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log = zap.NewNop()

var level = zap.NewAtomicLevelAt(
	zap.DebugLevel,
)

func Init() error {

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		MessageKey:     "msg",
		CallerKey:      "caller",
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
	}

	encoder := zapcore.NewJSONEncoder(
		encoderConfig,
	)

	core := zapcore.NewCore(
		encoder,
		zapcore.AddSync(os.Stdout),
		level,
	)

	Log = zap.New(
		core,
		zap.AddCaller(),
		zap.Fields(
			zap.String(
				"service",
				"PulseBrief",
			),
		),
	)

	return nil
}

func SetLevel(
	l zapcore.Level,
) {
	level.SetLevel(l)
}

func Debug(
	msg string,
	fields ...zap.Field,
) {
	Log.Debug(msg, fields...)
}

func Info(
	msg string,
	fields ...zap.Field,
) {
	Log.Info(msg, fields...)
}

func Warn(
	msg string,
	fields ...zap.Field,
) {
	Log.Warn(msg, fields...)
}

func Error(
	msg string,
	fields ...zap.Field,
) {
	Log.Error(msg, fields...)
}

func Sync() {
	_ = Log.Sync()
}

func FromContext(ctx context.Context) *zap.Logger {
	requestID := requestmeta.RequestID(ctx)

	if requestID == "" {
		return Log
	}

	return Log.With(zap.String("request_id", requestID))
}
