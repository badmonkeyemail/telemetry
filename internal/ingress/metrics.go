package ingress

import "sync/atomic"

type Metrics struct {
	DatagramsReceived atomic.Uint64
	BytesReceived     atomic.Uint64
	FramesAccepted    atomic.Uint64
	InvalidLength     atomic.Uint64
	QueueDrops        atomic.Uint64
	ReadErrors        atomic.Uint64
}
