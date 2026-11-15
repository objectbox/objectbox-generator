# JS runtime tests

These tests run generated JS bindings under Node (see `jsruntime_test.go`).
Each test case generates the bindings for a schema into `out/<case>/` and runs `<case>/test.mjs` there.

The bindings import the ObjectBox JS runtime via `#objectbox/js/...`.
`package.json` maps those imports to `stubs/`, which mirror the parts of the runtime the bindings use.
So these tests check that encoding and decoding round-trip values, but not the integration with a real store;
for that, see the opt-in DB smoke tests in `../db`.

This directory also holds the ESLint configuration (`eslint.config.js`) for `jslint_test.go`,
which lints the generated bindings and model files.

The tests need Node and the packages from `package.json` (`flatbuffers`, `eslint`).
Without them, they are skipped; to install the packages, run `npm ci` in this directory (`make test-depend` does that).
