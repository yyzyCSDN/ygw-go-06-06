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
