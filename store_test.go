package tempvolume

import (
	"context"
	"testing"
)

func TestStoreReturnsIndependentLabels(t *testing.T) {
	store := NewStore()
	volume := Volume{ID: "labels", CapacityMB: 10, State: StateAvailable, Labels: map[string]string{"kind": "scratch"}}
	if err := store.Put(context.Background(), volume); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Get(context.Background(), volume.ID)
	if err != nil {
		t.Fatal(err)
	}
	loaded.Labels["kind"] = "changed"
	again, err := store.Get(context.Background(), volume.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Labels["kind"] != "scratch" {
		t.Fatalf("stored labels changed through caller: %+v", again.Labels)
	}
}

func TestStoreListReturnsIndependentLabels(t *testing.T) {
	store := NewStore()
	volume := Volume{ID: "list-labels", CapacityMB: 10, State: StateAvailable, Labels: map[string]string{"kind": "scratch"}}
	if err := store.Put(context.Background(), volume); err != nil {
		t.Fatal(err)
	}
	listed, err := store.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != volume.ID {
		t.Fatalf("unexpected list result: %+v", listed)
	}
	// Mimic a caller that rewrites tags on the listed result for display/filtering.
	listed[0].Labels["kind"] = "changed"
	listed[0].Labels["filter"] = "display"

	again, err := store.Get(context.Background(), volume.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Labels["kind"] != "scratch" {
		t.Fatalf("stored labels changed through list result: %+v", again.Labels)
	}
	if _, leaked := again.Labels["filter"]; leaked {
		t.Fatalf("list-only label leaked into stored volume: %+v", again.Labels)
	}

	relisted, err := store.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if relisted[0].Labels["kind"] != "scratch" {
		t.Fatalf("stored labels changed through list result on re-list: %+v", relisted[0].Labels)
	}
	if _, leaked := relisted[0].Labels["filter"]; leaked {
		t.Fatalf("list-only label leaked on re-list: %+v", relisted[0].Labels)
	}
}
