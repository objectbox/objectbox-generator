package negative

// ERROR = can't prepare bindings for negative/sync-clock-not-synced.fail.go: sync-clock annotation can only be used on a property of a sync-enabled entity on property Clock found in SyncClockNotSynced

type SyncClockNotSynced struct {
	Id    uint64
	Clock uint64 `objectbox:"sync-clock"`
}
