# Architecture

## Boundaries

### 1. Ingress

`internal/ingress` owns UDP sockets, station identity, source address, receive timestamp, and socket-level counters. It does not know CCSDS fields.

### 2. Datagram framing

The current station contract is: one UDP datagram contains one station prefix followed by one fixed-length frame. `prefix_bytes` and `frame_length` are configured per station. The prefix is opaque and preserved. A later `PrefixDecoder` can interpret it when the ICD is available.

A datagram whose total length is not exactly `prefix_bytes + frame_length` is rejected and counted. No byte-stream concatenation or speculative resynchronization is performed.

### 3. CCSDS

`internal/ccsds` will own AOS and Space Packet decoding. Stateful VC services must be keyed by `(station_id, SCID, VCID)` so duplicate reception from multiple stations cannot corrupt cross-frame reassembly.

### 4. Telemetry

`internal/telemetry` owns mission-level parameter values and event types. It must not depend on UDP or a specific time-series database.

### 5. Fan-out

Storage and UDP publication are separate consumers of telemetry events. A slow database must not block network ingress or multicast sending. Each queue is bounded and queue drops/backlog are observable.

## Duplicate reception

Two stations may receive the same spacecraft transmission. Preserve both observations with `station_id`, receive time, and source endpoint. Do not deduplicate at the AOS decoder. Later, add a policy layer with configurable modes such as keep all observations, prefer a configured station, select the observation with best quality metadata, or deduplicate by a mission-defined packet identity and time window.

A packet identity must not be guessed solely from APID. Sequence count wraps and is not globally unique.

## Time semantics

- `receive_time`: captured by ingress in UTC.
- `onboard_time`: extracted from mission-specific telemetry time fields later.
- Keep both. Do not substitute server receive time for spacecraft generation time.
