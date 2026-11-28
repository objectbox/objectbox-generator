package negative

type DuplicateRelationTarget struct {
	Id uint64
}

type DuplicateRelationA struct {
	Targets []*DuplicateRelationTarget
}

type DuplicateRelationB struct {
	Targets []*DuplicateRelationTarget
}
