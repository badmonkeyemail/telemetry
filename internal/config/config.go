package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Config struct {
	Server   ServerConfig    `json:"server"`
	Stations []StationConfig `json:"stations"`
}

type ServerConfig struct {
	HTTPListen       string `json:"http_listen"`
	IngressQueueSize int    `json:"ingress_queue_size"`
	ShutdownTimeout  string `json:"shutdown_timeout"`
}

type StationConfig struct {
	ID              string `json:"id"`
	Listen          string `json:"listen"`
	PrefixBytes     int    `json:"prefix_bytes"`
	FrameLength     int    `json:"frame_length"`
	ReadBufferBytes int    `json:"read_buffer_bytes"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %q: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.Server.HTTPListen == "" {
		return fmt.Errorf("server.http_listen is required")
	}
	if c.Server.IngressQueueSize <= 0 {
		return fmt.Errorf("server.ingress_queue_size must be positive")
	}
	if c.Server.ShutdownTimeout == "" {
		return fmt.Errorf("server.shutdown_timeout is required")
	}
	if _, err := time.ParseDuration(c.Server.ShutdownTimeout); err != nil {
		return fmt.Errorf("invalid server.shutdown_timeout: %w", err)
	}
	if len(c.Stations) == 0 {
		return fmt.Errorf("at least one station must be configured")
	}
	ids, addresses := map[string]bool{}, map[string]bool{}
	for i, s := range c.Stations {
		if s.ID == "" || s.Listen == "" {
			return fmt.Errorf("stations[%d]: id and listen are required", i)
		}
		if ids[s.ID] {
			return fmt.Errorf("duplicate station id %q", s.ID)
		}
		if addresses[s.Listen] {
			return fmt.Errorf("duplicate station listen address %q", s.Listen)
		}
		ids[s.ID], addresses[s.Listen] = true, true
		if s.PrefixBytes < 0 {
			return fmt.Errorf("station %q: prefix_bytes cannot be negative", s.ID)
		}
		if s.FrameLength <= 0 {
			return fmt.Errorf("station %q: frame_length must be positive", s.ID)
		}
		if s.ReadBufferBytes == 0 {
			c.Stations[i].ReadBufferBytes = 4 << 20
		} else if s.ReadBufferBytes < 65535 {
			return fmt.Errorf("station %q: read_buffer_bytes must be at least 65535", s.ID)
		}
	}
	return nil
}
