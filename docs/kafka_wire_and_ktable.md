# Kafka Wire Compatibility & LSM-Tree Stream Tables

Chronos Event Stream v1.3.0 introduces:
* **Kafka Wire Protocol Compatibility**: Allows standard Kafka client libraries (librdkafka, sarama, kafka-python) to produce and fetch directly to Chronos.
* **LSM-Tree State Stores (KTable)**: Embedded fast key-value store for stateful stream aggregations and windowed joins.
* **Consumer Lag Webhook Alerting**: Automated notifications when consumer groups lag behind production watermarks.
* **Full-Duplex WebSockets**: High-throughput bidirectional client streaming.
