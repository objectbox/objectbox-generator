/*
 * ObjectBox Generator - a build time tool for ObjectBox
 * Copyright (C) 2026 ObjectBox Ltd. All rights reserved.
 * https://objectbox.io
 *
 * This file is part of ObjectBox Generator.
 *
 * ObjectBox Generator is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 * ObjectBox Generator is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with ObjectBox Generator.  If not, see <http://www.gnu.org/licenses/>.
 */

package jsgenerator_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/objectbox/objectbox-generator/v4/test/assert"
)

// jsRuntimeDirEnv names the environment variable that enables the JS DB smoke tests;
// it must point to a built checkout of the ObjectBox JS runtime (see testdata/db/README.md).
const jsRuntimeDirEnv = "OBX_JS_RUNTIME_DIR"

var dbTestDir = filepath.Join("testdata", "db")

func TestDbTypeful(t *testing.T) {
	dbTest(t, "typeful", filepath.Join("testdata", "typeful", "typeful.fbs"))
}

func TestDbRelations(t *testing.T) {
	dbTest(t, "relations", filepath.Join("testdata", "relations", "relations.fbs"))
}

// dbTest generates the bindings and model for the given schema and runs testdata/db/<caseName>/test.mjs against them,
// using the real ObjectBox JS runtime from the directory given by jsRuntimeDirEnv. Skipped if the variable isn't set.
func dbTest(t *testing.T, caseName, schemaFile string) {
	var runtimeRoot = os.Getenv(jsRuntimeDirEnv)
	if runtimeRoot == "" {
		t.Skipf("%s not set; skipping the JS DB smoke test (see %s)", jsRuntimeDirEnv,
			filepath.Join(dbTestDir, "README.md"))
	}
	// From here on, the test was requested explicitly, so missing prerequisites are failures, not skips.
	nodeExe, err := exec.LookPath("node")
	assert.NoErr(t, err)
	runtimeRoot, err = filepath.Abs(runtimeRoot)
	assert.NoErr(t, err)
	for _, required := range []string{filepath.Join("js", "index.js"), filepath.Join("node_modules", "flatbuffers")} {
		if _, err := os.Stat(filepath.Join(runtimeRoot, required)); err != nil {
			assert.Failf(t, "%s not found in %s=%s; is the runtime built (npm ci, npm run build)?",
				required, jsRuntimeDirEnv, runtimeRoot)
		}
	}

	// The generated code imports the runtime via "#objectbox/js/...", resolved by the "imports" of the nearest
	// package.json. Node doesn't allow "imports" targets inside node_modules, so map them to a symlink instead.
	// The flatbuffers package is linked from the runtime, so the generated code and the runtime share one copy.
	var projectDir = t.TempDir()
	var packageJson = `{
  "private": true,
  "type": "module",
  "imports": {
    "#objectbox/js/*": "./runtime/*"
  }
}
`
	assert.NoErr(t, os.WriteFile(filepath.Join(projectDir, "package.json"), []byte(packageJson), 0600))
	assert.NoErr(t, os.Symlink(filepath.Join(runtimeRoot, "js"), filepath.Join(projectDir, "runtime")))
	assert.NoErr(t, os.Mkdir(filepath.Join(projectDir, "node_modules"), 0755))
	assert.NoErr(t, os.Symlink(filepath.Join(runtimeRoot, "node_modules", "flatbuffers"),
		filepath.Join(projectDir, "node_modules", "flatbuffers")))
	copyFile(t, filepath.Join(dbTestDir, "helpers.mjs"), filepath.Join(projectDir, "helpers.mjs"))

	var caseDir = filepath.Join(projectDir, caseName)
	generateInto(t, caseDir, caseName, nil, schemaFile)
	copyFile(t, filepath.Join(dbTestDir, caseName, "test.mjs"), filepath.Join(caseDir, "test.mjs"))

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var cmd = exec.CommandContext(ctx, nodeExe, "test.mjs")
	cmd.Dir = caseDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		assert.Failf(t, "JS DB smoke test failed (%s):\n%s", err, output)
	}
	t.Logf("node output:\n%s", output)
}
