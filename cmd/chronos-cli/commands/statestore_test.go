package commands

import (
	"testing"
)

func TestInspectStateStore(t *testing.T) {
	sum := InspectStateStore("ktable-aggregates")
	if sum.TableName != "ktable-aggregates" || sum.KeyCount <= 0 {
		t.Fatalf("unexpected summary: %+v", sum)
	}
}
