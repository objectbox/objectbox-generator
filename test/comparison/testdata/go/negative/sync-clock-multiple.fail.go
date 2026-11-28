package negative

// ERROR = can't prepare bindings for negative/sync-clock-multiple.fail.go: only one property can be a sync-clock, but found multiple: Clock, Clock2 on entity SyncClockMultiple

// `objectbox:"sync"`
type SyncClockMultiple struct {
	Id     uint64
	Clock  uint64 `objectbox:"sync-clock"`
	Clock2 uint64 `objectbox:"sync-clock"`
}
