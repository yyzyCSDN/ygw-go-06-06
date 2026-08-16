package main

import (
	"context"
	"fmt"
	"time"

	"example.com/ygw-go-06-06"
)

func main() {
	service := tempvolume.NewService(time.Now)
	if err := service.Provision(context.Background(), tempvolume.Volume{ID: "demo-volume", CapacityMB: 128}); err != nil {
		panic(err)
	}
	lease, err := service.Acquire(context.Background(), "demo-worker", 64, time.Minute)
	if err != nil {
		panic(err)
	}
	if err := service.Mount(context.Background(), lease, "/tmp/demo-worker"); err != nil {
		panic(err)
	}
	snapshot, _ := service.Snapshot(context.Background())
	fmt.Printf("mounted %s; %d MB assigned to demo-worker\n", lease.VolumeID, snapshot.ByOwnerMB["demo-worker"])
}
