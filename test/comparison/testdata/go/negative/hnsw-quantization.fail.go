package negative

// ERROR = can't prepare bindings for negative/hnsw-quantization.fail.go: annotation 'hnsw-quantization' value 'TurboQuant5' unknown, must be one of: None, TurboQuant1, TurboQuant1_5, TurboQuant2, TurboQuant3, TurboQuant4, ScalarQuant8 on property Vector found in HnswQuantization

type HnswQuantization struct {
	Id     uint64
	Vector []float32 `objectbox:"index:hnsw hnsw-dimensions:2 hnsw-quantization:TurboQuant5"`
}
