package negative

// ERROR = can't prepare bindings for negative/sync-precedence-id.fail.go: the ID property Id can not be used as sync-precedence on entity SyncPrecedenceId

// `objectbox:"sync"`
type SyncPrecedenceId struct {
	Id uint64 `objectbox:"sync-precedence"`
}
