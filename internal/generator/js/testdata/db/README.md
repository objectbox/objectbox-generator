# JS DB smoke tests

These opt-in tests (see `jsdb_test.go`) run the generated JS bindings and model
against the real ObjectBox JS runtime and core library, i.e. with an actual (in-memory) database.
They complement the runtime tests in `../runtime`, which only use stubs of the runtime.

To run them, set `OBX_JS_RUNTIME_DIR` to a built checkout of the ObjectBox JS runtime (objectbox-typescript),
e.g. after `npm ci`, fetching the core library and `npm run build` there:

```bash
OBX_JS_RUNTIME_DIR=/path/to/objectbox-typescript go test ./internal/generator/js/ -run TestDb -count=1 -v
```

Without the variable, the tests are skipped.
The runtime version must support what the generator emits (e.g. relations, all property types).
In GitLab CI, the `test:js-db` job runs them with the runtime's build artifacts, if configured (see `.gitlab-ci.yml`).

Each test case generates the bindings for a schema into a temporary directory, next to a `package.json`
that maps the runtime imports (`#objectbox/js/...`) to the runtime checkout, and runs `<case>/test.mjs` there.
