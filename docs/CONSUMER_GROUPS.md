# Consumer Group & Rebalance Protocol

Chronos coordinates distributed consumers through group rebalancing:
- **Range Assignor**: Assigns contiguous partition slices to sorted consumer members.
- **Round-Robin Assignor**: Alternates partition assignments evenly across all live members.
- **Heartbeat & Deadlock Protection**: Stale members failing to heartbeat within the timeout window are evicted.
