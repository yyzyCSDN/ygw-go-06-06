package tempvolume

import (
	"context"
	"errors"
	"path/filepath"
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

func TestRejectedReleaseKeepsActiveMount(t *testing.T) {
	service := NewService(time.Now)
	if err := service.Provision(context.Background(), Volume{ID: "vol-rejected-release", CapacityMB: 64}); err != nil {
		t.Fatal(err)
	}
	lease, err := service.Acquire(context.Background(), "worker", 32, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	path := "/tmp/active"
	if err := service.Mount(context.Background(), lease, path); err != nil {
		t.Fatal(err)
	}
	stale := lease
	stale.Token = "wrong-token"
	if err := service.Release(context.Background(), stale); !errors.Is(err, ErrInvalidLease) {
		t.Fatalf("expected invalid lease, got %v", err)
	}
	if mounted, ok := service.MountPath(lease.VolumeID); !ok || mounted != filepath.Clean(path) {
		t.Fatalf("rejected release removed active mount: path=%q ok=%v", mounted, ok)
	}
}
