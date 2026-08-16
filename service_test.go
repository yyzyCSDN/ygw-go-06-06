package tempvolume

import (
	"context"
	"testing"
	"time"
)

func TestAcquireMountReleaseLifecycle(t *testing.T) {
	now := time.Unix(100, 0)
	service := NewService(func() time.Time { return now })
	service.SetQuota("worker", 100)
	if err := service.Provision(context.Background(), Volume{ID: "vol-1", CapacityMB: 64}); err != nil {
		t.Fatal(err)
	}
	lease, err := service.Acquire(context.Background(), "worker", 32, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Mount(context.Background(), lease, "/tmp/job-1"); err != nil {
		t.Fatal(err)
	}
	if err := service.Release(context.Background(), lease); err != nil {
		t.Fatal(err)
	}
	volume, err := service.Volume(context.Background(), lease.VolumeID)
	if err != nil {
		t.Fatal(err)
	}
	if volume.State != StateAvailable || volume.Owner != "" {
		t.Fatalf("unexpected released volume: %+v", volume)
	}
}

func TestExpiredLeaseIsSweptAndUnmounted(t *testing.T) {
	now := time.Unix(200, 0)
	service := NewService(func() time.Time { return now })
	if err := service.Provision(context.Background(), Volume{ID: "vol-2", CapacityMB: 32}); err != nil {
		t.Fatal(err)
	}
	lease, err := service.Acquire(context.Background(), "worker", 16, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Mount(context.Background(), lease, "/tmp/job-2"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Second)
	released, err := service.Sweep(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(released) != 1 || released[0] != lease.VolumeID {
		t.Fatalf("unexpected sweep result: %v", released)
	}
}

func TestListResultDoesNotPolluteStoredVolumeLabels(t *testing.T) {
	now := time.Unix(300, 0)
	service := NewService(func() time.Time { return now })
	service.SetQuota("worker", 100)
	if err := service.Provision(context.Background(), Volume{
		ID:         "vol-tags",
		CapacityMB: 64,
		State:      StateAvailable,
		Labels:     map[string]string{"env": "prod", "team": "core"},
	}); err != nil {
		t.Fatal(err)
	}

	// Resource page lists volumes and rewrites tags on the result for filtering/display.
	volumes, err := service.store.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for i := range volumes {
		volumes[i].Labels["env"] = "filtered"
		volumes[i].Labels["display"] = "page"
	}

	// Querying the same volume by id must still report the original stored labels.
	again, err := service.Volume(context.Background(), "vol-tags")
	if err != nil {
		t.Fatal(err)
	}
	if again.Labels["env"] != "prod" {
		t.Fatalf("stored labels polluted through list result: %+v", again.Labels)
	}
	if again.Labels["team"] != "core" {
		t.Fatalf("stored labels polluted through list result: %+v", again.Labels)
	}
	if _, leaked := again.Labels["display"]; leaked {
		t.Fatalf("list-only label leaked into stored volume: %+v", again.Labels)
	}
}
