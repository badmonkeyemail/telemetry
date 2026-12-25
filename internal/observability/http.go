package observability

import (
	"fmt"
	"net/http"

	"github.com/badmonkeyemail/telemetry/internal/ingress"
)

func NewHandler(metrics *ingress.Metrics) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		_, _ = fmt.Fprintf(w,
			"# TYPE telemetry_udp_datagrams_received_total counter\ntelemetry_udp_datagrams_received_total %d\n"+
				"# TYPE telemetry_udp_bytes_received_total counter\ntelemetry_udp_bytes_received_total %d\n"+
				"# TYPE telemetry_frames_accepted_total counter\ntelemetry_frames_accepted_total %d\n"+
				"# TYPE telemetry_invalid_datagram_length_total counter\ntelemetry_invalid_datagram_length_total %d\n"+
				"# TYPE telemetry_ingress_queue_drops_total counter\ntelemetry_ingress_queue_drops_total %d\n"+
				"# TYPE telemetry_udp_read_errors_total counter\ntelemetry_udp_read_errors_total %d\n",
			metrics.DatagramsReceived.Load(), metrics.BytesReceived.Load(),
			metrics.FramesAccepted.Load(), metrics.InvalidLength.Load(),
			metrics.QueueDrops.Load(), metrics.ReadErrors.Load())
	})
	return mux
}
