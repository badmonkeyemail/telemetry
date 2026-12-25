# Telemetry Platform

A Go-based telemetry ingestion and processing platform for multiple ground stations.

## Goals

The platform is organized into five independent capabilities:

1. **UDP ingress** — receive fixed-length datagrams from multiple ground stations. Each datagram contains a station-specific opaque prefix followed by exactly one AOS Transfer Frame.
2. **CCSDS processing** — decode AOS Transfer Frames, route Virtual Channels, extract Space Packets, and decode mission telemetry parameters.
3. **Real-time distribution** — publish decoded telemetry to downstream systems over UDP.
4. **Time-series storage** — persist telemetry values with their timestamps and source provenance.
5. **Operations monitoring** — expose per-station reception, throughput, frame, loss, parsing, and storage metrics.

## Data flow

```text
Ground Stations
    |
    v
UDP Ingress
    |
    v
Station Envelope / Prefix Adapter
    |
    v
AOS Transfer Frame Decoder
    |
    v
Virtual Channel Router
    |
    v
M_PDU / B_PDU Processing
    |
    v
Space Packet Extraction
    |
    v
Mission Telemetry Decoder
    |
    +------> UDP Publisher
    |
    +------> Time-Series Database
    |
    +------> Metrics / Monitoring
```

## Important design constraints

- One UDP datagram carries one complete fixed-length transfer frame, preceded by a station-specific prefix.
- The prefix layout is currently treated as opaque configuration-driven data. Its fields must not be assumed until the ground-station ICD is available.
- Processing state must be isolated by at least `StationID + SCID + VCID`; different stations may use identical CCSDS identifiers.
- Duplicate observations from different stations should retain source identity and reception timestamps. Deduplication or source selection belongs in a separate policy layer, not in the AOS decoder.
- Storage and downstream publishing should use independent bounded queues so a slow consumer does not block ingestion or the other consumer.

## Development status

This repository is being built incrementally. Protocol decoding, telemetry parameter definitions, persistent storage, and downstream UDP publishing are implemented in stages. Do not treat an interface or stub as a completed production feature.

## Configuration

See [configs/config.example.json](configs/config.example.json) for the configuration template once the application scaffold is added.

## Development

The project targets Go 1.23 or later.

Run tests:

```bash
go test ./...
```
