# Binary Storage Format Specification

Each commit log segment consists of contiguous binary records:

```
+------------+-------------+---------------+------------+-----------+-------+-----------+-------+
| Magic Byte | Offset (8B) | Timestamp(8B) | CRC32 (4B) | KLen (4B) |  Key  | VLen (4B) | Value |
+------------+-------------+---------------+------------+-----------+-------+-----------+-------+
```

### Sparse Index (.index)
Fixed 16-byte index entries mapping virtual message offsets to exact byte positions on disk:
- `Offset`: 8 bytes BigEndian
- `Physical Position`: 8 bytes BigEndian
