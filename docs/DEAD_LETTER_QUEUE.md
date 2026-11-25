# Dead-Letter Queue (DLQ) Specification

Chronos automatically diverts unprocessable or corrupted records to a dedicated DLQ partition:
- Max Redelivery Threshold: Default 3 attempts.
- Destination: `dlq.<topic_name>`
- Audit Headers: Injected with failure reason and original publish timestamp.
