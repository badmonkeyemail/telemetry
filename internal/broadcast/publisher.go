package broadcast

import (
	"context"

	"github.com/badmonkeyemail/telemetry/internal/telemetry"
)

type Publisher interface {
	Publish(context.Context, telemetry.Event) error
	Close() error
}
