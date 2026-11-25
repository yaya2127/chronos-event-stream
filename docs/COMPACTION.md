# Log Compaction Algorithm

Key-based compaction retains only the latest state for each record key, eliminating superseded records:
1. Scan phase: Builds offset map of latest keys across segments.
2. Rewrite phase: Re-emits records that match the highest recorded offset.
