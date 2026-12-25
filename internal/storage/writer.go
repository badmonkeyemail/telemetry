package storage

import (
	"context"

	"github.com/badmonkeyemail/telemetry/internal/telemetry"
)

type Writer interface {
	WriteBatch(context.Context, []telemetry.Event) error
	Close() error
}
