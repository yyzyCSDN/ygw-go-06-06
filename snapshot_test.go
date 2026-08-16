package tempvolume

import (
	"context"
	"testing"
	"time"
)

// TestSummarizeEmptyCollectionIsExtendable guards against the nil-map panic
// that used to happen when no temporary volumes exist yet. Every field must be
// readable and the caller must be able to append a preview entry to ByOwnerMB
// without panicking, even for an empty snapshot.
func TestSummarizeEmptyCollectionIsExtendable(t *testing.T) {
	snapshot := Summarize(nil)

	if snapshot.TotalMB != 0 || snapshot.UsedMB != 0 {
		t.Fatalf("empty snapshot should have zero totals: %+v", snapshot)
	}
	if snapshot.Available != 0 || snapshot.Leased != 0 || snapshot.Mounted != 0 {
		t.Fatalf("empty snapshot should have zero counts: %+v", snapshot)
	}
	if snapshot.ByOwnerMB == nil {
		t.Fatal("ByOwnerMB must be initialized so callers can extend it")
	}
	if len(snapshot.ByOwnerMB) != 0 {
		t.Fatalf("empty snapshot should have no owner entries: %+v", snapshot.ByOwnerMB)
	}

	// Adding a preview entry must not panic and must be visible afterwards.
	snapshot.ByOwnerMB["preview-owner"] = 64
	if snapshot.ByOwnerMB["preview-owner"] != 64 {
		t.Fatalf("preview entry not stored: %+v", snapshot.ByOwnerMB)
	}
}

// TestSummarizeVolumesWithoutOwnerIsExtendable covers the with-volumes case
// where no volume has been assigned an owner yet (e.g. everything is still
// StateAvailable). ByOwnerMB must still be a non-nil, writable map.
func TestSummarizeVolumesWithoutOwnerIsExtendable(t *testing.T) {
	volumes := []Volume{
		{ID: "vol-a", CapacityMB: 32, State: StateAvailable},
		{ID: "vol-b", CapacityMB: 64, State: StateAvailable},
	}
	snapshot := Summarize(volumes)

	if snapshot.TotalMB != 96 || snapshot.Available != 2 {
		t.Fatalf("unexpected totals for ownerless volumes: %+v", snapshot)
	}
	if snapshot.ByOwnerMB == nil {
		t.Fatal("ByOwnerMB must be initialized even when no volume has an owner")
	}
	if len(snapshot.ByOwnerMB) != 0 {
		t.Fatalf("ownerless volumes should produce no owner entries: %+v", snapshot.ByOwnerMB)
	}
	// The caller can still append a preview entry without panicking.
	snapshot.ByOwnerMB["preview-owner"] = 16
	if snapshot.ByOwnerMB["preview-owner"] != 16 {
		t.Fatalf("preview entry not stored: %+v", snapshot.ByOwnerMB)
	}
}

// TestSummarizeAggregatesByOwner confirms the populated case still aggregates
// capacity per owner correctly after the change.
func TestSummarizeAggregatesByOwner(t *testing.T) {
	volumes := []Volume{
		{ID: "vol-a", CapacityMB: 32, State: StateLeased, Owner: "worker"},
		{ID: "vol-b", CapacityMB: 64, State: StateMounted, Owner: "worker"},
		{ID: "vol-c", CapacityMB: 16, State: StateLeased, Owner: "admin"},
	}
	snapshot := Summarize(volumes)

	if snapshot.TotalMB != 112 {
		t.Fatalf("unexpected total: %d", snapshot.TotalMB)
	}
	if snapshot.Leased != 2 || snapshot.Mounted != 1 {
		t.Fatalf("unexpected state counts: %+v", snapshot)
	}
	if got := snapshot.ByOwnerMB["worker"]; got != 96 {
		t.Fatalf("worker total = %d, want 96", got)
	}
	if got := snapshot.ByOwnerMB["admin"]; got != 16 {
		t.Fatalf("admin total = %d, want 16", got)
	}
}

// TestSummarizeDoesNotShareState ensures each returned snapshot owns an
// independent ByOwnerMB map. Mutating one snapshot (or appending preview data)
// must never leak into another snapshot.
func TestSummarizeDoesNotShareState(t *testing.T) {
	volumes := []Volume{
		{ID: "vol-a", CapacityMB: 32, State: StateLeased, Owner: "worker"},
	}
	first := Summarize(volumes)
	second := Summarize(volumes)

	// Mutating the first snapshot's owner map must not affect the second.
	first.ByOwnerMB["preview-owner"] = 999
	if _, leaked := second.ByOwnerMB["preview-owner"]; leaked {
		t.Fatal("preview entry leaked from one snapshot into another")
	}
	if second.ByOwnerMB["worker"] != 32 {
		t.Fatalf("second snapshot corrupted: %+v", second.ByOwnerMB)
	}
}

// TestServiceSnapshotEmptyIsExtendable reproduces the reported panic: with no
// volumes provisioned, a caller adding a preview entry to the owner summary
// must not panic, and the service must keep its internal state intact.
func TestServiceSnapshotEmptyIsExtendable(t *testing.T) {
	service := NewService(func() time.Time { return time.Unix(0, 0) })

	snapshot, err := service.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.ByOwnerMB == nil {
		t.Fatal("ByOwnerMB must be initialized for an empty service snapshot")
	}
	// This is the operation that used to panic on a nil map.
	snapshot.ByOwnerMB["preview-owner"] = 50
	if snapshot.ByOwnerMB["preview-owner"] != 50 {
		t.Fatalf("preview entry not stored: %+v", snapshot.ByOwnerMB)
	}

	// The preview write must not have leaked into the service: a fresh
	// snapshot still has no owner entries.
	fresh, err := service.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, leaked := fresh.ByOwnerMB["preview-owner"]; leaked {
		t.Fatalf("preview entry leaked into service state: %+v", fresh.ByOwnerMB)
	}
}
