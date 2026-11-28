package negative

// ERROR = can't prepare bindings for negative/hnsw-without-index.fail.go: The HNSW annotation 'hnsw-search-level' is only allowed after an 'index' annotation set to 'hnsw'. on property Vector found in HnswWithoutIndex

type HnswWithoutIndex struct {
	Id     uint64
	Vector []float32 `objectbox:"hnsw-search-level:3"`
}
