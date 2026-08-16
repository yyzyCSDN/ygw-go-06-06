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
