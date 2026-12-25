# Ground-station UDP interface checklist

The receiver currently assumes one UDP datagram contains:

```text
+---------------------------+------------------------------+
| station-specific prefix  | fixed-length AOS frame       |
+---------------------------+------------------------------+
| prefix_bytes              | frame_length                 |
+---------------------------+------------------------------+
```

The prefix is not parsed yet. Before implementing its decoder, obtain the ground-station ICD and confirm:

1. Exact prefix length for each station.
2. Prefix field layout, field widths, byte order, signedness, and versioning.
3. Whether station identity is in the prefix, source IP/port, or both.
4. Whether a datagram is always exactly one frame (including retransmissions/diagnostic modes).
5. Exact AOS transfer-frame length in bytes.
6. Whether the prefix or frame has an independent checksum.
7. AOS configuration per data stream: TFVN, SCID/VCID allocation, FHEC, FECF, OCF, insert-zone length, and VC service type.
8. Whether all stations use the same AOS frame configuration.
9. Whether the ground station can expose datagram sequence numbers or quality indicators.
10. Whether duplicate data is expected and whether timestamps/quality metrics are included.

Do not infer prefix semantics from a few observed bytes without a documented contract or validated sample set.
