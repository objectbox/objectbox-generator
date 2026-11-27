# AGENTS.md

This file provides guidance to AI coding agents (e.g. Claude Code) when working with code in this repository.

## What this is

ObjectBox Generator: a Go CLI (`objectbox-generator`) that generates ObjectBox database bindings
for C, C++ (11/14+), JavaScript (preview) from FlatBuffers schemas (`.fbs`), and for Go from annotated Go structs.
Each run also maintains `objectbox-model.json`, which holds the persistent entity/property/relation IDs and UIDs.

## Build & test

Requires Go, Make, CMake and a C++ toolchain.
`internal/generator/flatbuffersc` uses cgo and links static libraries
from `third_party/flatbuffers-c-bridge/cmake-build/`.
Everything that imports it (the CLI, the C/JS generators, most tests)
**won't build until `make depend` (or `make`) has run**.

```bash
make                    # = make depend build; produces ./objectbox-generator (statically linked except on macOS)
make test-depend        # one-off: builds flatcc and downloads the objectbox-c lib into third_party/ (needed by tests)
make test               # go test -timeout 1h ./...
go clean -testcache     # clean the test cache
```

Running a subset (test flags are defined per package, so always target the package):

```bash
# JS tests (not part of test/comparison); need Node and `npm ci` in internal/generator/js/testdata/runtime
# (done by make test-depend), otherwise most of them are skipped
go test ./internal/generator/js/ -count=1
go test ./internal/generator/js/ -run TestRuntimeTypeful -count=1 -v
# Opt-in JS DB smoke tests against the real ObjectBox JS runtime (see internal/generator/js/testdata/db/README.md)
OBX_JS_RUNTIME_DIR=/path/to/built/objectbox-typescript go test ./internal/generator/js/ -run TestDb -count=1 -v

# Comparison (golden-file) tests; conf keys: fbs-c, fbs-cpp, fbs-cpp11, go
go test ./test/comparison/ -count=1 -args -target=fbs-cpp/typeful   # one conf/case
go test ./test/comparison/ -count=1 -args -target=go                 # one conf, all cases
go test ./test/comparison/ -count=1 -args -update                    # rewrite .expected files (combine with -target)

# Integration tests (generate, then build and run C/C++ via CMake against objectbox-c)
go test ./test/integration/typeful/ -insource     # -insource writes generated code into the source dir for inspection
# -insource is defined by the shared test/integration package; test/integration/cmake doesn't import it
# (it has its own flags, e.g. -projects, -nocleanup), so don't pass -insource with ./test/integration/...
```

`-short` skips the second generation pass and the compile step in comparison tests.
The Go `compile` sub-tests in `test/comparison` are currently skipped (`t.Skip` in `go-helper.go`);
generation output is still compared.

## Architecture

**Pipeline** (`internal/generator/generator.go`, `Process`):
1. If the input is a directory or pattern (`dir`, `*.fbs`, `./...`), first clean previously generated files.
2. Load or create `objectbox-model.json` (`model.LoadOrCreateModel`), validate it, and upgrade its model version.
3. For each source file: `CodeGenerator.ParseSource` produces a fresh `model.ModelInfo`.
   `merge.go` merges it into the stored model
   (matching by UID annotation first, then by name; assigning new IDs/UIDs; handling renames and removals).
   Then `Finalize()` runs, then `WriteBindingFiles`.
4. Directory/pattern runs only: remove entities that weren't present in any file.
   Then write the JSON model and `WriteModelBindingFile`.

**Per-language generators** implement the `generator.CodeGenerator` interface:
- `internal/generator/c`: C and C++.
  `CGenerator{PlainC, LangVersion}` selects C / C++11 / C++14.
- `internal/generator/js`: JS preview (`.obx.js` + `objectbox-model.js`).
  Its `schema-reader.go`, `maps.go` and `meta.go` started as **forks of the C generator's files**
  and have diverged on purpose (e.g. JS has the `flex` annotation and more vector types;
  C has `external-name`/`external-type`).
  When fixing shared logic in one, check whether the other copy needs the same fix, but don't sync them blindly.
- `internal/generator/go`: parses Go sources with `go/ast` + `go/types` (`ast-reader.go`)
  and formats output with `go/format`.

**Shared pieces**:
- `internal/generator/model`: the language-neutral model and JSON persistence.
  IDs are `IdUid` strings (`"id:uid"`); `Last*Id` fields track the highest assigned IDs.
- Language-specific data reaches templates through `Meta` hooks
  (`model.EntityMeta` / `PropertyMeta` / `StandaloneRelationMeta`).
  Each generator's reader sets `Meta`, and `Merge()` re-binds it to the stored model entity.
  Templates then call things like `$property.Meta.JsName` / `CppName`.
  `Meta` only exists for entities of the source file currently being processed (it's cleared before each file):
  binding templates iterate `.Model.EntitiesWithMeta`,
  while model templates iterate `.Model.Entities` and must not use `Meta`.
- `internal/generator/binding`: shared `Object`/`Field`/`Annotation` types that the readers build on
  (e.g. the C/JS `fbsObject` embeds `binding.Object`).
- Templates are Go `text/template` strings in `*/templates/*.go`, with helper funcs in `templates/functions.go`.
- `internal/generator/flatbuffersc`: cgo wrapper over `third_party/flatbuffers-c-bridge`.
  It parses `.fbs` into the FlatBuffers reflection schema
  and also embeds `flatc` (`objectbox-generator FLATC <args>`).
  `flatbuffersc/reflection/` is generated by `scripts/update-flatbuffersc-reflection.sh`; don't hand-edit it.

**Entry points**:
- `cmd/generatorcmd.go`: shared flag parsing and the `clean` action.
- `cmd/objectbox-generator`: the main CLI (`-c`/`-cpp`/`-cpp11`/`-go`/`-js`, `-out`, `-out-headers`, `-model`).
- `cmd/objectbox-gogen`: a `Main()` consumed by the objectbox-go repo for `go:generate`.

## Making changes

- **Testing policy: golden-file tests are discouraged; prefer behavioral tests.**
  Golden files (the `.expected` files in `test/comparison`)
  lead to "change avalanches": a small generator change rewrites large amounts of expected output,
  and the real change drowns in the diff, so reviewers miss errors.
  Don't add new golden test cases or `.expected` files.
  Only regenerate the existing ones (and review the diff) when the generated output changes.
  Instead, test behavior: compile and run the generated code (see `test/integration`),
  optionally combined with a few targeted "contains" checks on the generated code.
- **Templates / output of one generator:** run that language's tests;
  if golden files change, regenerate them with `-update` and review the diff:
  - C/C++: `go test ./test/comparison/ -count=1 -args -target=fbs-cpp` (likewise `fbs-c`, `fbs-cpp11`),
    plus the relevant integration packages, e.g. `go test ./test/integration/typeful/ -count=1` (seconds each).
    `test/integration/cmake` is slower and needs network access:
    its CMake projects `FetchContent` objectbox-c from GitHub.
  - Go: `go test ./test/comparison/ -count=1 -args -target=go`
  - JS: `go test ./internal/generator/js/` runs the generated code under Node against stubs of the runtime
    (`testdata/runtime`), lints all generated files with ESLint (`TestLint`),
    and checks that a second generator run produces the same output.
    For full DB round-trips, also run the opt-in smoke tests (`TestDb*`, see `testdata/db/README.md`)
    against a runtime version that supports what the generator emits.
    When the generated code uses more of the runtime API, extend the stubs in `testdata/runtime/stubs/`;
    as the stubs can drift from the real runtime, run the smoke tests then, too.
- **`model/`, `merge.go`, `binding/` or `generator.go`:** this affects every language, so run `make test`.
- **New property type:** add it in `model/constants.go` (`PropertyType*` and `PropertyTypeNames`).
  The numeric values must match objectbox-c.
  Then add it to the type mapping of each reader that should produce it
  (`schema-reader.go` and `maps.go` in `c/` and `js/`, `setBasicType` in `go/ast-reader.go`)
  and to that language's templates and `templates/functions.go`.
  Readers can differ: e.g. only JS produces Flex and most vector types.
- **New annotation:** add it to `supportedEntityAnnotations` / `supportedPropertyAnnotations`
  in every reader that should accept it (`c/` and `js/` `schema-reader.go`, `go/ast-reader.go`).
  Unknown annotations are rejected.
  Handle it in `binding/field.go` (properties) or `binding/object.go` (entities, standalone relations).
- **Adding tests:**
  - Integration test (the default for C/C++): create a `test/integration/<case>/` dir with the `.fbs` schema(s),
    `cpp/main.cpp` and a `_test.go` that runs `integration.CCppTestConf.CommonExecute`; see `typeful/`.
  - Negative comparison case: a `*.fail.<ext>` source that declares the expected error in a comment,
    either `// ERROR = <text>` or `/* ERROR:` with the text on the following lines and `*/` at the end.
    These assert an error message, not generated output, so they don't cause change avalanches.
  - JS: add a runtime test case (a `testdata/runtime/<case>/test.mjs` and a `TestRuntime*` function)
    and add new schemas to `TestLint`.
    Extend the DB smoke tests (`testdata/db/`) only sparingly, for what the stubs can't cover.

## Conventions & gotchas

- The module path is `github.com/objectbox/objectbox-generator/v4` even though releases are 5.x.
- Stay compatible with old Go.
  `go.mod` says `go 1.11`, so generics and `any` aren't available.
  CI also builds with Go 1.18, so don't use newer standard-library packages like `slices` or `maps`.
- `go.mod` must never gain a dependency on `objectbox-go` (circular).
  `test/basics_test.go` enforces this.
  Go comparison tests copy sources to temp dirs partly to avoid the go tool adding it.
- `generator.Version` is the release version.
  `generator.VersionId` must be bumped when generated code changes incompatibly (the Go runtime checks it).
- Entities, properties and relations are matched to the stored model by UID first, then by name (`merge.go`).
  A rename without the UID therefore gets a new ID/UID, and the old one is dropped, losing its data.
  Missing properties and relations are always dropped.
  Missing entities are only dropped on directory/pattern runs.
- An empty `uid` annotation is a deliberate request:
  generation fails and the error prints the current UID to put into the annotation (needed before renaming).
  For entities and relations the error says `model entity/relation UID = …`.
  For properties it offers `[rename]` (current UID)
  and `[change/reset]` (a fresh UID, which recreates the property and drops its data).
  See the `EmptyUid.fail.fbs` and `rename-*` test cases.
- Golden tests use a fixed-seed `rand` for UIDs, so adding an entity shifts the UIDs of many properties
  (one source of the change avalanches above; see `test/comparison/README.md`).
  Test schemas should cover each case only once: avoid redundant properties and annotations across test cases.
- In comparison testdata, `*.fail.<ext>` sources are negative tests (generation must fail).
  `objectbox-model.json.initial` seeds the model before generation.
  `compile-error.expected` asserts a build failure.
- Go source files carry the AGPL license header.
- Markdown files: lines are at most 120 characters, and each sentence starts on a new line
  (wrap longer sentences at a clause boundary), so diffs stay readable.
  This applies in full to new files and to this file.
  In existing files, only reflow the lines you edit anyway; don't reformat untouched text.
  Check with e.g. `awk 'length > 120 {print FILENAME ":" FNR}' AGENTS.md`.
- Releases: GitLab CI publishes to GitHub on `vX.Y.Z` tags
  and to npm (`npm/` packages wrap the binaries) on `npm-X.Y.Z` tags.
  `scripts/set-objectbox-c-version.sh` bumps the objectbox-c version used by tests/examples.
