ObjectBox Generator changelog
=============================

## Next release

Go

* Sync conflict resolution: `objectbox:"sync-clock"` and `objectbox:"sync-precedence"` annotations
  for a 64-bit integer property of a sync-enabled entity (requires ObjectBox Go with library 5.3.1+)
* Fail for standalone (many-to-many) relations with the same name in an entity (e.g. from embedded structs);
  previously, they silently shared one relation
* Standalone (many-to-many) relations have their names in the model (requires ObjectBox Go with `Model.RelationName()`)
* Unique on-conflict strategy "replace": `objectbox:"unique:replace"` replaces (deletes) an existing conflicting object
  on put; unknown strategies fail (also for C/C++ and JS, which accept `unique=replace` now, too)
* HNSW index (vector search) for `[]float32`: `objectbox:"index:hnsw hnsw-dimensions:..."` and the other `hnsw-*`
  annotations, including the 6.0 parameters `hnsw-quantization`, `hnsw-build-level`, `hnsw-search-level`,
  `hnsw-quantization-oversample`, `hnsw-quantization-rescore-factor`, `hnsw-brute-force-max-candidates`,
  `hnsw-filtered-search-max-nodes` and `hnsw-random-seed` (Go-only for now), and the `LateInit` flag (all languages)

## 5.1.0-beta (2026-01-08)

TypeScript/JavaScript

* Add Entity_ metadata class to reference properties when building queries
* Adjust to core abstraction
* Various minor improvements to the generated JavaScript code

## 5.0.0 (2025-11-27)

C/C++

* Support for external name and type annotations
* Add the new vector distance type "Geo"
* Bump the CMake min version to 3.5 for compatibility with CMake 4.x

Go

* Support for external name and type annotations

TypeScript/JavaScript

* Releasing a preview of JavaScript code generation, which can be used with the ObjectBox TS/JS library 

Older releases are available at https://github.com/objectbox/objectbox-generator/releases.
