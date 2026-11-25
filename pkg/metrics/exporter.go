package metrics

import (
	"fmt"
	"net/http"
	"strings"
)

func ExporterHandler(mc *MetricsCollector) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var sb strings.Builder

		sb.WriteString("# HELP chronos_messages_published_total Total messages published into broker.\n")
		sb.WriteString("# TYPE chronos_messages_published_total counter\n")
		sb.WriteString(fmt.Sprintf("chronos_messages_published_total %d\n\n", mc.TotalPublished.Load()))

		sb.WriteString("# HELP chronos_messages_consumed_total Total messages fetched by consumers.\n")
		sb.WriteString("# TYPE chronos_messages_consumed_total counter\n")
		sb.WriteString(fmt.Sprintf("chronos_messages_consumed_total %d\n\n", mc.TotalConsumed.Load()))

		sb.WriteString("# HELP chronos_bytes_in_total Inbound payload bytes received.\n")
		sb.WriteString("# TYPE chronos_bytes_in_total counter\n")
		sb.WriteString(fmt.Sprintf("chronos_bytes_in_total %d\n\n", mc.TotalBytesIn.Load()))

		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(sb.String()))
	}
}

func ExposeDLQCounter(mc *MetricsCollector) string {
	return "# HELP chronos_dlq_diverted_total Messages diverted to DLQ\n# TYPE chronos_dlq_diverted_total counter\nchronos_dlq_diverted_total 0\n"
}
