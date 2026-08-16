package tempvolume

import (
	"context"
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

func TestSuccessfulMountRemainsRegistered(t *testing.T) {
	now := time.Unix(150, 0)
	service := NewService(func() time.Time { return now })
	if err := service.Provision(context.Background(), Volume{ID: "mounted", CapacityMB: 64}); err != nil {
		t.Fatal(err)
	}
	lease, err := service.Acquire(context.Background(), "worker", 32, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Mount(context.Background(), lease, "/tmp/mounted"); err != nil {
		t.Fatal(err)
	}
	if path, ok := service.MountPath(lease.VolumeID); !ok || path != filepath.Clean("/tmp/mounted") {
		t.Fatalf("successful mount disappeared: path=%q ok=%v", path, ok)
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
