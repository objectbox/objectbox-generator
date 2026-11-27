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
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	jsgenerator "github.com/objectbox/objectbox-generator/v4/internal/generator/js"
	"github.com/objectbox/objectbox-generator/v4/test/assert"
)

// TestLint generates the bindings and model files for all JS test schemas and runs ESLint on them
// (configuration: testdata/runtime/eslint.config.js). This catches e.g. undefined identifiers like wrong enum
// references or missing imports, which only fail at runtime, and unused imports or variables.
func TestLint(t *testing.T) {
	nodeExe, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found; skipping the JS lint test")
	}
	var eslintScript = filepath.Join("node_modules", "eslint", "bin", "eslint.js") // relative to runtimeDir
	if _, err := os.Stat(filepath.Join(runtimeDir, eslintScript)); err != nil {
		t.Skipf("eslint package not found; run `npm ci` in %s to enable the JS lint test", runtimeDir)
	}
	versionOutput, err := exec.Command(nodeExe, "--version").Output()
	assert.NoErr(t, err)
	if version := strings.TrimSpace(string(versionOutput)); !eslintSupportsNode(version) {
		t.Skipf("ESLint needs Node ^20.19, ^22.13 or >= 24; found %s", version)
	}

	// Each case is generated into its own directory below runtimeDir, so ESLint picks up the configuration there.
	var lintDir = filepath.Join("out", "lint") // relative to runtimeDir
	var outDir = filepath.Join(runtimeDir, lintDir)
	var schema = func(dir, name string) string { return filepath.Join(dir, name, name+".fbs") }
	generateInto(t, filepath.Join(outDir, "relations"), "relations", nil, schema("testdata", "relations"))
	generateInto(t, filepath.Join(outDir, "typeful"), "typeful", nil, schema("testdata", "typeful"))
	generateInto(t, filepath.Join(outDir, "typeful-nan-as-null"), "typeful", &jsgenerator.JSGenerator{NaNAsNull: true},
		schema("testdata", "typeful"))
	generateInto(t, filepath.Join(outDir, "typeful-empty-string-as-null"), "typeful",
		&jsgenerator.JSGenerator{EmptyStringAsNull: true}, schema("testdata", "typeful"))
	generateInto(t, filepath.Join(outDir, "unsigned"), "unsigned", nil, schema(runtimeDir, "unsigned"))
	generateInto(t, filepath.Join(outDir, "names"), "names", nil, schema(runtimeDir, "names"))
	generateInto(t, filepath.Join(outDir, "removed"), "removed", nil,
		filepath.Join(runtimeDir, "removed", "removed.before.fbs"), schema(runtimeDir, "removed"))
	// An entity with flags (sync) covers the conditional OBXEntityFlags import of the model file.
	var syncedSchema = filepath.Join(t.TempDir(), "synced.fbs")
	assert.NoErr(t, os.WriteFile(syncedSchema, []byte("/// objectbox:sync\ntable Synced {\n    id: ulong;\n}\n"), 0600))
	generateInto(t, filepath.Join(outDir, "synced"), "synced", nil, syncedSchema)

	var cmd = exec.Command(nodeExe, eslintScript, "--max-warnings=0", lintDir)
	cmd.Dir = runtimeDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		assert.Failf(t, "ESLint reported problems in the generated code (%s); generated files kept in %s:\n%s",
			err, outDir, output)
	}
	assert.NoErr(t, os.RemoveAll(outDir))
}

// eslintSupportsNode returns whether the ESLint version in testdata/runtime/package.json (v10) supports the given
// Node version (e.g. "v24.16.0"); see the "engines" of the eslint package: ^20.19.0 || ^22.13.0 || >=24.
func eslintSupportsNode(version string) bool {
	var major, minor int
	if _, err := fmt.Sscanf(version, "v%d.%d", &major, &minor); err != nil {
		return false
	}
	return (major == 20 && minor >= 19) || (major == 22 && minor >= 13) || major >= 24
}
