package model

import (
	"net"
	"time"
)

// RawFrame is one validated fixed-length frame received from a station.
// Prefix is kept opaque until the station interface control document (ICD)
// defines its fields, encoding, and byte order.
type RawFrame struct {
	StationID  string
	Prefix     []byte
	Frame      []byte
	RemoteAddr *net.UDPAddr
	ReceivedAt time.Time
	DatagramID uint64
}
