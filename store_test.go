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
	volume := Volume{ID: "listed", CapacityMB: 10, State: StateAvailable, Labels: map[string]string{"kind": "scratch"}}
	if err := store.Put(context.Background(), volume); err != nil {
		t.Fatal(err)
	}
	listed, err := store.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	listed[0].Labels["kind"] = "changed"
	again, err := store.Get(context.Background(), volume.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Labels["kind"] != "scratch" {
		t.Fatalf("stored labels changed through list result: %+v", again.Labels)
	}
}
