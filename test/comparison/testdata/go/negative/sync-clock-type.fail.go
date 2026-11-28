package negative

// ERROR = can't prepare bindings for negative/sync-clock-type.fail.go: invalid underlying type 'Int' for sync-clock field; expecting a long (64-bit integer) that is not the ID on property Clock found in SyncClockType

// `objectbox:"sync"`
type SyncClockType struct {
	Id    uint64
	Clock int32 `objectbox:"sync-clock"`
}
