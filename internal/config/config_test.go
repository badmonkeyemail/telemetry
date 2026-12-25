package config

import "testing"

func TestValidateRequiresStations(t *testing.T) {
	cfg := Config{
		Server: ServerConfig{HTTPListen: ":8080", IngressQueueSize: 10, ShutdownTimeout: "5s"},
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error when no stations are configured")
	}
}

func TestValidateRejectsDuplicateStationIDs(t *testing.T) {
	cfg := Config{
		Server: ServerConfig{HTTPListen: ":8080", IngressQueueSize: 10, ShutdownTimeout: "5s"},
		Stations: []StationConfig{
			{ID: "s1", Listen: ":10001", FrameLength: 1024},
			{ID: "s1", Listen: ":10002", FrameLength: 1024},
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected duplicate station ID error")
	}
}
