package client

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientPublish(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	c := NewClient(server.URL)
	err := c.Publish("test-topic", "k", "v")
	if err != nil {
		t.Fatalf("client publish failed: %v", err)
	}
}
