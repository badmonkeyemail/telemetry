package pipeline

import (
	"context"
	"log/slog"

	"github.com/badmonkeyemail/telemetry/internal/ccsds"
	"github.com/badmonkeyemail/telemetry/internal/model"
)

type Worker struct {
	input     <-chan model.RawFrame
	processor ccsds.FrameProcessor
	logger    *slog.Logger
}

func NewWorker(input <-chan model.RawFrame, processor ccsds.FrameProcessor, logger *slog.Logger) *Worker {
	return &Worker{input: input, processor: processor, logger: logger}
}

func (w *Worker) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case frame, ok := <-w.input:
			if !ok {
				return
			}
			events, err := w.processor.Process(ctx, frame)
			if err != nil {
				w.logger.Warn("frame processing failed", "station", frame.StationID, "datagram_id", frame.DatagramID, "error", err)
				continue
			}
			if len(events) > 0 {
				// Event dispatch to storage and publisher is added in a later milestone.
				w.logger.Debug("telemetry events decoded", "count", len(events), "station", frame.StationID)
			}
		}
	}
}
