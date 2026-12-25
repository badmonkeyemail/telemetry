package ingress

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"sync/atomic"
	"time"

	"github.com/badmonkeyemail/telemetry/internal/config"
	"github.com/badmonkeyemail/telemetry/internal/model"
)

type UDPServer struct {
	cfg     config.StationConfig
	output  chan<- model.RawFrame
	metrics *Metrics
	logger  *slog.Logger
	nextID  atomic.Uint64
}

func NewUDPServer(cfg config.StationConfig, output chan<- model.RawFrame, metrics *Metrics, logger *slog.Logger) *UDPServer {
	return &UDPServer{cfg: cfg, output: output, metrics: metrics, logger: logger}
}

func (s *UDPServer) ListenAndServe(ctx context.Context) error {
	addr, err := net.ResolveUDPAddr("udp", s.cfg.Listen)
	if err != nil {
		return fmt.Errorf("station %s resolve %q: %w", s.cfg.ID, s.cfg.Listen, err)
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return fmt.Errorf("station %s listen %q: %w", s.cfg.ID, s.cfg.Listen, err)
	}
	defer conn.Close()

	if s.cfg.ReadBufferBytes > 0 {
		if err := conn.SetReadBuffer(s.cfg.ReadBufferBytes); err != nil {
			s.logger.Warn("could not set UDP socket read buffer", "station", s.cfg.ID, "error", err)
		}
	}
	s.logger.Info("station UDP listener started", "station", s.cfg.ID, "listen", s.cfg.Listen,
		"prefix_bytes", s.cfg.PrefixBytes, "frame_length", s.cfg.FrameLength)

	buf := make([]byte, 65535)
	expected := s.cfg.PrefixBytes + s.cfg.FrameLength
	for {
		_ = conn.SetReadDeadline(time.Now().Add(time.Second))
		n, remote, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			s.metrics.ReadErrors.Add(1)
			return fmt.Errorf("station %s UDP read: %w", s.cfg.ID, err)
		}

		s.metrics.DatagramsReceived.Add(1)
		s.metrics.BytesReceived.Add(uint64(n))
		if n != expected {
			s.metrics.InvalidLength.Add(1)
			s.logger.Warn("discarding datagram with unexpected length",
				"station", s.cfg.ID, "remote", remote.String(),
				"actual_bytes", n, "expected_bytes", expected)
			continue
		}

		prefix := append([]byte(nil), buf[:s.cfg.PrefixBytes]...)
		frame := append([]byte(nil), buf[s.cfg.PrefixBytes:n]...)
		item := model.RawFrame{
			StationID:  s.cfg.ID,
			Prefix:     prefix,
			Frame:      frame,
			RemoteAddr: cloneUDPAddr(remote),
			ReceivedAt: time.Now().UTC(),
			DatagramID: s.nextID.Add(1),
		}
		select {
		case s.output <- item:
			s.metrics.FramesAccepted.Add(1)
		case <-ctx.Done():
			return nil
		default:
			s.metrics.QueueDrops.Add(1)
			s.logger.Warn("ingress queue full; dropping datagram", "station", s.cfg.ID, "remote", remote.String())
		}
	}
}

func cloneUDPAddr(a *net.UDPAddr) *net.UDPAddr {
	if a == nil {
		return nil
	}
	out := *a
	out.IP = append(net.IP(nil), a.IP...)
	return &out
}
