# Changelog - Chronos Distributed Event Stream

## [v1.3.0] - 2026-11-28
### Added
- Kafka Wire Protocol binary compatibility shim (ApiKeyProduce & ApiKeyFetch)
- Embedded LSM-Tree Key-Value state store (`MemTable` & `SSTable`) for KTable streaming aggregations
- Automated Consumer Group lag alerting rules with Slack/PagerDuty webhook dispatchers
- Full-duplex bidirectional WebSocket streaming tunnel with backpressure channel buffers
- CLI inspection utility `chronos-cli state` for monitoring materialized state table sizes

## [v1.2.0] - 2026-11-26
- ChaCha20-Poly1305 symmetric record payload encryption and HMAC-SHA256 signer
- Central Schema Registry with multi-version compatibility checking
- Write-Ahead Log (WAL) engine with 10ms batch-fsync durability flusher
- In-Sync Replicas (ISR) tracking and automated failover election
- AsyncProducer client SDK with microsecond linger batching
