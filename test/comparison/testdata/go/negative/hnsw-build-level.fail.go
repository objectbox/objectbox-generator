package negative

// ERROR = can't prepare bindings for negative/hnsw-build-level.fail.go: annotation 'hnsw-build-level' value 11 out of range [1, 10] on property Vector found in HnswBuildLevel

type HnswBuildLevel struct {
	Id     uint64
	Vector []float32 `objectbox:"index:hnsw hnsw-dimensions:2 hnsw-build-level:11"`
}
