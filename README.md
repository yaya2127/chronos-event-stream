# ⚡ Chronos Event Stream

[![Go Version](https://img.shields.io/badge/go-1.22-blue.svg)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Build Status](https://img.shields.io/badge/build-passing-brightgreen.svg)](#)

A high-throughput distributed event streaming engine and message broker built in Go with zero external dependencies. Features zero-copy append-only commit logs, sparse binary indices, dynamic consumer group rebalancing, and Prometheus metrics.

---

## ✨ Features

- **Append-Only Commit Logs**: Sequential disk I/O with automated segment rolling and retention pruning.
- **Binary Sparse Index**: $O(\log N)$ binary search seeks mapping virtual offsets to physical disk bytes.
- **Consumer Group Coordination**: Dynamic member rebalancing (Range & Round-Robin assignors) and persistent offset commits.
- **Dual Wire Protocol**: High-performance multiplexed TCP server alongside a RESTful HTTP & Server-Sent Events (SSE) gateway.
- **Data Integrity**: IEEE CRC32 checksums verified on every record encode/decode pass.
- **Zero External Dependencies**: Pure Go standard library architecture.
- **Observability**: Built-in Prometheus `/metrics` exporter tracking publishing throughput and consumer lag.

---

## 🚀 Quickstart

### Build and Run
```bash
# Clone the repository
git clone https://github.com/yaya2127/chronos-event-stream.git
cd chronos-event-stream

# Run tests
go test -v ./...

# Build binary
go build -o bin/chronos-server ./cmd/chronos

# Start broker
./bin/chronos-server -config config/config.json
```

### Docker
```bash
docker-compose up -d --build
```

---

## 📊 Ports

| Port | Protocol | Description |
|---|---|---|
| `9092` | TCP | Native binary command wire protocol |
| `8080` | HTTP | REST API & Server-Sent Events (SSE) streaming |
| `9100` | HTTP | Prometheus metrics endpoint (`/metrics`) |

---

## 👤 Author
- **Yared Kinfe** ([@yaya2127](https://github.com/yaya2127))
- Portfolio: [yareds.tech](https://yareds.tech)

## 🏷️ Release
- **v1.0.0**: Production-ready event streaming engine with binary commit logs, consumer groups, TCP wire protocol, and Prometheus metrics.

## 🏷️ Release v1.1.0
- **v1.1.0**: Added batch Gzip payload compression, Dead-Letter Queue (DLQ) automated diversion, WebSocket event streaming, in-memory ring buffer log tailing, and chronos-cli utility.

## v1.2.0 Release Highlights
* **Cryptographic Security**: ChaCha20-Poly1305 payload encryption & tamper detection.
* **Write-Ahead Log (WAL)**: Configurable durability with 10ms batch fsync flushes.
* **In-Sync Replicas (ISR)**: Fault-tolerant multi-node partition replication.
* **Tiered Cold Storage**: Transparent offloading of sealed log segments.

## v1.3.0 Release Highlights
* **Kafka Wire Compatibility**: Direct integration with standard Kafka client drivers.
* **LSM-Tree KTable State Stores**: In-memory and SSTable materialized state aggregations.
* **Consumer Lag Webhook Alerts**: Proactive SLA monitoring for downstream consumers.
* **Full-Duplex WebSockets**: Bidirectional event streaming over a single TCP socket.
