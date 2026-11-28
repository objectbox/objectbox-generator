package negative

// ERROR = can't prepare bindings for negative/unique-unknown.fail.go: unknown unique on-conflict strategy 'ignore'; expecting fail or replace on property Key found in UniqueUnknown

type UniqueUnknown struct {
	Id  uint64
	Key string `objectbox:"unique:ignore"`
}
