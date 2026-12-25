package ccsds

import (
	"context"
	"fmt"

	"github.com/badmonkeyemail/telemetry/internal/model"
	"github.com/badmonkeyemail/telemetry/internal/telemetry"
)

// StubProcessor intentionally does not pretend to decode AOS. Replace it
// after station framing and AOS channel configuration are confirmed.
type StubProcessor struct{}

func (StubProcessor) Process(_ context.Context, frame model.RawFrame) ([]telemetry.Event, error) {
	if len(frame.Frame) < 6 {
		return nil, fmt.Errorf("AOS frame too short: %d bytes", len(frame.Frame))
	}
	return nil, nil
}
