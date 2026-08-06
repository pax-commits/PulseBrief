package requestmeta

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type contextKey struct{}

type Metadata struct {
	RequestID string
}

func NewContext(parent context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(parent, timeout)

	metadata := Metadata{
		RequestID: "req-" + uuid.NewString(),
	}

	return context.WithValue(ctx, contextKey{}, metadata), cancel
}

func FromContext(ctx context.Context) Metadata {
	if ctx == nil {
		return Metadata{}
	}

	metadata, ok := ctx.Value(contextKey{}).(Metadata)
	if !ok {
		return Metadata{}
	}

	return metadata
}

func RequestID(ctx context.Context) string {
	return FromContext(ctx).RequestID
}
