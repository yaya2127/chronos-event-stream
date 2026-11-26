# Tiered Cold Storage Offloading

Chronos offloads sealed read-only segments to secondary cold tiers:
* Free up expensive NVMe memory-mapped cache.
* Retain years of event history with transparent background index fetches.
