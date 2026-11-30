# Changelog

## [v1.4.0] - 2026-11-30
### Added
- Raft distributed consensus state machine with AppendEntries and RequestVote.
- Zero-allocation slab byte buffer pool preventing Go GC pauses.
- Kafka Wire Protocol v2 produce and fetch binary frame engine.
- Tiered cold storage engine with S3/MinIO archival and local disk hole punching.
- PostgreSQL CDC replication stream parser with Debezium-compatible transformation.
- SIMD-accelerated event payload filter.
- Key-based log compaction for event deduplication.
- `chronos-admin` CLI for cluster rebalancing.
