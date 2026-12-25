package ccsds

import (
	"context"

	"github.com/badmonkeyemail/telemetry/internal/model"
	"github.com/badmonkeyemail/telemetry/internal/telemetry"
)

// FrameProcessor converts one complete AOS transfer frame into zero or more
// decoded telemetry events. The first milestone uses a stub implementation.
type FrameProcessor interface {
	Process(context.Context, model.RawFrame) ([]telemetry.Event, error)
}
