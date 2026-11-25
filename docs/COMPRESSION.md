# Payload Compression

Chronos supports native batch record compression to minimize disk usage and network transmission latency:

- **Gzip**: Standard DEFLATE compression with compression ratio up to 70%.
- **None**: Zero CPU overhead for already-compressed payloads (e.g. images, videos).
