package negative

// ERROR = can't prepare bindings for negative/sync-clock-precedence-same.fail.go: sync-clock and sync-precedence annotations cannot be used on the same property on property Clock found in SyncClockPrecedenceSame

// `objectbox:"sync"`
type SyncClockPrecedenceSame struct {
	Id    uint64
	Clock int64 `objectbox:"sync-clock sync-precedence"`
}
