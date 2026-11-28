package alerting

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type WebhookPayload struct {
	AlertTitle string    `json:"title"`
	Group      string    `json:"group"`
	LagRecords uint64    `json:"lag_records"`
	Severity   string    `json:"severity"`
	Timestamp  time.Time `json:"timestamp"`
}

type WebhookDispatcher struct {
	webhookURL string
	client     *http.Client
}

func NewWebhookDispatcher(url string) *WebhookDispatcher {
	return &WebhookDispatcher{
		webhookURL: url,
		client:     &http.Client{Timeout: 5 * time.Second},
	}
}

func (d *WebhookDispatcher) Dispatch(ctx context.Context, p WebhookPayload) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", d.webhookURL, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook responded with error status: %d", resp.StatusCode)
	}
	return nil
}
