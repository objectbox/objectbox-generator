package negative

// ERROR = can't prepare bindings for negative/duplicate-relation.fail.go: duplicate relation name Targets on property Targets found in DuplicateRelation.DuplicateRelationB

type DuplicateRelation struct {
	Id                 uint64
	DuplicateRelationA `objectbox:"inline"`
	DuplicateRelationB `objectbox:"inline"`
}
