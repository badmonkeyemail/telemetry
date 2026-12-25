package ingress

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/badmonkeyemail/telemetry/internal/config"
	"github.com/badmonkeyemail/telemetry/internal/model"
)

func TestUDPServerSeparatesPrefixAndFrame(t *testing.T) {
	probe, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	addr := probe.LocalAddr().(*net.UDPAddr)
	_ = probe.Close()

	cfg := config.StationConfig{ID: "test", Listen: addr.String(), PrefixBytes: 2, FrameLength: 6}
	queue := make(chan model.RawFrame, 1)
	metrics := &Metrics{}
	logger := slog.New(slog.NewTextHandler(testWriter{t}, nil))
	server := NewUDPServer(cfg, queue, metrics, logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe(ctx) }()
	time.Sleep(100 * time.Millisecond)

	client, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	deadline := time.Now().Add(2 * time.Second)
	for {
		_, err := client.Write([]byte{0xAA, 0xBB, 1, 2, 3, 4, 5, 6})
		if err != nil {
			t.Fatal(err)
		}
		select {
		case got := <-queue:
			if len(got.Prefix) != 2 || len(got.Frame) != 6 {
				t.Fatalf("unexpected prefix/frame lengths: %d/%d", len(got.Prefix), len(got.Frame))
			}
			if got.Prefix[0] != 0xAA || got.Frame[0] != 1 {
				t.Fatalf("unexpected split: prefix=%v frame=%v", got.Prefix, got.Frame)
			}
			cancel()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("server did not stop")
			}
			return
		case <-time.After(20 * time.Millisecond):
			if time.Now().After(deadline) {
				t.Fatal("timed out waiting for frame")
			}
		}
	}
}

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) { w.t.Log(string(p)); return len(p), nil }
