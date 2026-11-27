/*
 * ObjectBox Generator - a build time tool for ObjectBox
 * Copyright (C) 2018-2026 ObjectBox Ltd. All rights reserved.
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
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/objectbox/objectbox-generator/v4/internal/generator"
	jsgenerator "github.com/objectbox/objectbox-generator/v4/internal/generator/js"
	"github.com/objectbox/objectbox-generator/v4/test/assert"
)

// The JS runtime tests run the generated bindings under Node; see testdata/runtime/README.md.
var runtimeDir = filepath.Join("testdata", "runtime")

func TestRuntimeRelations(t *testing.T) {
	runtimeTest(t, "relations", nil, filepath.Join("testdata", "relations", "relations.fbs"))
}

func TestRuntimeTypeful(t *testing.T) {
	runtimeTest(t, "typeful", nil, filepath.Join("testdata", "typeful", "typeful.fbs"))
}

func TestRuntimeUnsigned(t *testing.T) {
	runtimeTest(t, "unsigned", nil, filepath.Join(runtimeDir, "unsigned", "unsigned.fbs"))
}

func TestRuntimeNames(t *testing.T) {
	runtimeTest(t, "names", nil, filepath.Join(runtimeDir, "names", "names.fbs"))
}

func TestRuntimeRemovedProperties(t *testing.T) {
	runtimeTest(t, "removed", nil,
		filepath.Join(runtimeDir, "removed", "removed.before.fbs"), filepath.Join(runtimeDir, "removed", "removed.fbs"))
}

func TestRuntimeNaNAsNull(t *testing.T) {
	runtimeTest(t, "nan-as-null", &jsgenerator.JSGenerator{NaNAsNull: true},
		filepath.Join(runtimeDir, "nan-as-null", "nan-as-null.fbs"))
}

func TestRuntimeEmptyStringAsNull(t *testing.T) {
	runtimeTest(t, "empty-string-as-null", &jsgenerator.JSGenerator{EmptyStringAsNull: true},
		filepath.Join(runtimeDir, "empty-string-as-null", "empty-string-as-null.fbs"))
}

// runtimeTest generates the bindings for the given schema files and runs testdata/runtime/<caseName>/test.mjs
// against them. Multiple schema files are generated one after the other as the same source file,
// sharing the model JSON, e.g. to test the bindings after a property was removed from the schema.
// A nil codeGenerator uses the default JS generator options.
func runtimeTest(t *testing.T, caseName string, codeGenerator *jsgenerator.JSGenerator, schemaFiles ...string) {
	nodeExe, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found; skipping the JS runtime test")
	}
	if _, err := os.Stat(filepath.Join(runtimeDir, "node_modules", "flatbuffers")); err != nil {
		t.Skipf("flatbuffers package not found; run `npm ci` in %s to enable the JS runtime test", runtimeDir)
	}
	// Generate below runtimeDir, so Node resolves the runtime stubs (package.json imports) and flatbuffers.
	var outDir = filepath.Join(runtimeDir, "out", caseName)
	generateInto(t, outDir, caseName, codeGenerator, schemaFiles...)
	copyFile(t, filepath.Join(runtimeDir, caseName, "test.mjs"), filepath.Join(outDir, "test.mjs"))

	var cmd = exec.Command(nodeExe, "test.mjs")
	cmd.Dir = outDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		assert.Failf(t, "JS runtime test failed (%s); generated files kept in %s:\n%s", err, outDir, output)
	}
	t.Logf("node output:\n%s", output)
	assert.NoErr(t, os.RemoveAll(outDir))
}

// generateInto (re)creates outDir and generates the bindings for the given schema files into it,
// as <caseName>.obx.js and objectbox-model.js. Multiple schema files are generated one after the other
// as the same source file, sharing the model JSON. A nil codeGenerator uses the default JS generator options.
func generateInto(t *testing.T, outDir, caseName string, codeGenerator *jsgenerator.JSGenerator, schemaFiles ...string) {
	if codeGenerator == nil {
		codeGenerator = &jsgenerator.JSGenerator{}
	}
	assert.NoErr(t, os.RemoveAll(outDir))
	assert.NoErr(t, os.MkdirAll(outDir, 0755))

	var sourceFile = filepath.Join(outDir, caseName+".fbs")
	for _, schemaFile := range schemaFiles {
		copyFile(t, schemaFile, sourceFile)
		assert.NoErr(t, generator.Process(generator.Options{
			ModelInfoFile: generator.ModelInfoFile(outDir),
			Rand:          rand.New(rand.NewSource(0)),
			CodeGenerator: codeGenerator,
			InPath:        sourceFile,
			OutPath:       outDir,
		}))
	}
}
