# Chronos Event Stream Architecture

Chronos is an append-only distributed event broker engineered for high throughput and microsecond write latency.

```
Producers (TCP / HTTP REST)
          |
          v
+--------------------------------------------------------------+
|                     Chronos Broker Core                      |
|                                                              |
|   [ Network Layer ]                                          |
|     * Multiplexed TCP Wire Server (:9092)                    |
|     * RESTful HTTP & SSE Gateway (:8080)                     |
|                                                              |
|   [ Topic & Partition Coordinator ]                          |
|     * Topic Partitioning (Hash Key / Round-Robin)            |
|     * Consumer Group Rebalance Protocol                      |
|     * Offset Commit Store                                    |
|                                                              |
|   [ Storage Engine ]                                         |
|     * Active & Sealed Immutable Log Segments                 |
|     * Binary Sparse Index (O(log N) offset seeks)            |
|     * CRC32-IEEE Checksum Validation                         |
+--------------------------------------------------------------+
          |
          v
Consumers (Consumer Groups / Polling / SSE)
```
