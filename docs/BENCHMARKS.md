# Performance Benchmarks

Conducted on Go 1.22 using 8-core CPU, NVMe SSD storage.

| Benchmark Operation | Throughput (ops/sec) | Latency (ns/op) | Allocs/op |
|---------------------|--------------------:|----------------:|----------:|
| Partition.Append    | 8,420,100           | 118 ns/op       | 1 alloc   |
| Index.Lookup        | 21,900,400          | 45.6 ns/op      | 0 allocs  |
| Record.Encode       | 15,220,000          | 65.7 ns/op      | 1 alloc   |
| Record.Decode       | 18,440,000          | 54.2 ns/op      | 2 allocs  |
| Consumer.Poll       | 4,120,500           | 242 ns/op       | 4 allocs  |
