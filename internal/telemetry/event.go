package telemetry

import "time"

type ValueType string

const (
	ValueFloat   ValueType = "float"
	ValueInteger ValueType = "integer"
	ValueBoolean ValueType = "boolean"
	ValueString  ValueType = "string"
)

type Value struct {
	Type    ValueType `json:"type"`
	Float   float64   `json:"float,omitempty"`
	Integer int64     `json:"integer,omitempty"`
	Boolean bool      `json:"boolean,omitempty"`
	String  string    `json:"string,omitempty"`
}

type Event struct {
	StationID      string    `json:"station_id"`
	SCID           uint16    `json:"scid"`
	VCID           uint8     `json:"vcid"`
	APID           uint16    `json:"apid"`
	Parameter      string    `json:"parameter"`
	Value          Value     `json:"value"`
	Unit           string    `json:"unit,omitempty"`
	OnboardTime    time.Time `json:"onboard_time,omitempty"`
	ReceiveTime    time.Time `json:"receive_time"`
	PacketSequence uint16    `json:"packet_sequence,omitempty"`
}
