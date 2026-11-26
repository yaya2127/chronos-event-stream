# Write-Ahead Log (WAL) Durability Semantics

Three configurable durability modes:
1. `DurabilityNone`: Maximum ingestion throughput via OS page cache buffers.
2. `DurabilityBatchFsync`: Balanced low-latency batched disk flushes every 10ms.
3. `DurabilitySync`: Strict synchronous disk flush for financial transactions.
