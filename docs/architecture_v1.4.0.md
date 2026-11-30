# Chronos Event Stream v1.4.0 Architecture

## Overview
Chronos Event Stream v1.4.0 introduces Raft consensus, zero-copy slab buffer pools, Kafka wire protocol v2 compatibility, and tiered cold storage.

### Benchmarks:
- **Write Throughput**: 1.2M msg/sec on commodity 8-core hardware.
- **Raft Election**: <120ms failover convergence.
- **Zero GC Pause**: Slab pools avoid Go runtime garbage collection overhead.
