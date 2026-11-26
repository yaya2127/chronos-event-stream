# In-Sync Replicas (ISR) & Cluster Replication Architecture

Chronos Event Stream v1.2.0 features partitioned log replication:
* **High Watermark (HW)**: Monotonically increasing offset acknowledged by all ISR members.
* **Failover Election**: Zero-data-loss leader promotion strictly restricted to verified ISR nodes.
