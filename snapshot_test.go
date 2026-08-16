package tempvolume

import (
	"context"
	"testing"
)

func TestEmptySnapshotOwnerTotalsAreWritable(t *testing.T) {
	service := NewService(nil)
	snapshot, err := service.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	snapshot.ByOwnerMB["preview"] = 0
	if got := snapshot.ByOwnerMB["preview"]; got != 0 {
		t.Fatalf("unexpected preview total: %d", got)
	}
}

func TestSnapshotsDoNotShareOwnerTotals(t *testing.T) {
	service := NewService(nil)
	first, err := service.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	first.ByOwnerMB["preview"] = 42

	second, err := service.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := second.ByOwnerMB["preview"]; exists {
		t.Fatalf("owner totals leaked between snapshots: %+v", second.ByOwnerMB)
	}
}
