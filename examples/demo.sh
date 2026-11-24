#!/usr/bin/env bash
# Chronos Event Stream Quick Demo

BROKER_HTTP="http://localhost:8080"

echo "=== 1. Creating Topic 'device-metrics' with 3 partitions ==="
curl -s -X POST "$BROKER_HTTP/api/v1/topics" \
  -H "Content-Type: application/json" \
  -d '{"name": "device-metrics", "partitions": 3}'
echo -e "\n"

echo "=== 2. Producing Event ==="
curl -s -X POST "$BROKER_HTTP/api/v1/produce" \
  -H "Content-Type: application/json" \
  -d '{"topic": "device-metrics", "key": "sensor-alpha", "value": "{\"temperature\": 23.4, \"humidity\": 61.2}"}'
echo -e "\n"

echo "=== 3. Fetching Records ==="
curl -s "$BROKER_HTTP/api/v1/fetch?topic=device-metrics&partition=0&offset=0"
echo -e "\n"
