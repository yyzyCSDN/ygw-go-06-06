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
	snapshot := Snapshot{}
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
			if snapshot.ByOwnerMB == nil {
				snapshot.ByOwnerMB = make(map[string]int64)
			}
			snapshot.ByOwnerMB[volume.Owner] += volume.CapacityMB
		}
	}
	return snapshot
}
