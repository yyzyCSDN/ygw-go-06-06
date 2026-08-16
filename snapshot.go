package tempvolume

type Snapshot struct {
	TotalMB   int64
	UsedMB    int64
	Available int
	Leased    int
	Mounted   int
	ByOwnerMB map[string]int64
}

func Summarize(volumes []Volume) Snapshot {
	// ByOwnerMB is allocated up front so an empty snapshot (no volumes, or only
	// ownerless volumes) stays safe to read from and extend — writing a preview
	// entry must never panic on a nil map. A fresh map is created per call, so
	// returned snapshots never share state with each other or the service.
	snapshot := Snapshot{ByOwnerMB: make(map[string]int64)}
	for _, volume := range volumes {
		snapshot.TotalMB += volume.CapacityMB
		snapshot.UsedMB += volume.UsedMB
		switch volume.State {
		case StateAvailable:
			snapshot.Available++
		case StateLeased:
			snapshot.Leased++
		case StateMounted:
			snapshot.Mounted++
		}
		if volume.Owner != "" {
			snapshot.ByOwnerMB[volume.Owner] += volume.CapacityMB
		}
	}
	return snapshot
}
