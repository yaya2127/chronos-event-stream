# Changelog - Chronos Distributed Event Stream

## [v1.2.0] - 2026-11-26
### Added
- ChaCha20-Poly1305 symmetric record payload encryption and HMAC-SHA256 tamper verification
- Central Schema Registry with multi-version compatibility checking (JSON, Protobuf)
- Write-Ahead Log (WAL) engine with background batch-fsync flusher loop
- In-Sync Replicas (ISR) tracking and automated failover leader election
- Vector RecordBatch format with CRC32 batch envelope integrity checks
- High-throughput AsyncProducer client with microsecond linger timing
- Tiered storage driver for cold segment offloading
- Dedicated benchmarking tool `chronos-bench` with percentile latency analytics
