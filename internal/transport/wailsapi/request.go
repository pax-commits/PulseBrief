package wailsapi

import (
	logger "PulseBrief/internal/common"
	"PulseBrief/internal/common/requestmeta"
	"context"
	"time"

	"go.uber.org/zap"
)

const requestTimeout = 30 * time.Second

func executeRequest[T any](parent context.Context, operation string, fn func(context.Context) (T, error)) (T, error) {
	ctx, cancel := requestmeta.NewContext(parent, requestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	startedAt := time.Now()

	log.Info("api request started", zap.String("operation", operation))

	result, err := fn(ctx)
	if err != nil {
		log.Error(
			"api request failed",
			zap.String("operation", operation),
			zap.Duration("duration", time.Since(startedAt)),
			zap.Error(err),
		)

		var zero T
		return zero, err
	}

	log.Info(
		"api request completed",
		zap.String("operation", operation),
		zap.Duration("duration", time.Since(startedAt)),
	)

	return result, nil
}

func executeRequestWithoutResult(parent context.Context, operation string, fn func(context.Context) error) error {
	_, err := executeRequest(parent, operation, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, fn(ctx)
	})

	return err
}
