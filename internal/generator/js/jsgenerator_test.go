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
	"bytes"
	"flag"
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/objectbox/objectbox-generator/v4/internal/generator"
	jsgenerator "github.com/objectbox/objectbox-generator/v4/internal/generator/js"
	"github.com/objectbox/objectbox-generator/v4/test/assert"
)

// Overwrites the golden ".expected" files in testdata with the generated content.
// It's up to the developer to check whether the newly generated files are correct before committing.
var updateExpected = flag.Bool("update", false, "update the golden '.expected' files with the generated content")

// TestGenerateRelations is a golden-file test: it runs the JS generator on a schema with a to-one relation
// property and a standalone to-many relation, and compares all outputs to testdata/relations/*.expected files.
// Note: a second generator run with the model JSON from the first run must produce the same outputs
// (relation IDs/targets are then resolved from the stored model instead of being newly assigned).
func TestGenerateRelations(t *testing.T) {
	generateAndCompare(t, "relations")
}

// TestGenerateTypeful is a golden-file test covering all property types the JS generator supports
// (scalars, date/date-nano, flex, all vector types) as well as the emission of a value index,
// a unique property and an HNSW index.
func TestGenerateTypeful(t *testing.T) {
	generateAndCompare(t, "typeful")
}

// generateAndCompare runs the JS generator on testdata/<name>/<name>.fbs and compares all outputs
// to the golden files in the same directory.
func generateAndCompare(t *testing.T, name string) {
	var tempDir = t.TempDir()
	var testDir = filepath.Join("testdata", name)
	var sourceFile = filepath.Join(tempDir, name+".fbs")
	copyFile(t, filepath.Join(testDir, name+".fbs"), sourceFile)

	var options = generator.Options{
		ModelInfoFile: generator.ModelInfoFile(tempDir),
		// NOTE zero seed for test-only - avoid changes caused by random numbers by fixing them to the same seed
		Rand:          rand.New(rand.NewSource(0)),
		CodeGenerator: &jsgenerator.JSGenerator{},
		InPath:        sourceFile,
		OutPath:       tempDir,
	}

	for i := 0; i <= 1; i++ {
		if i == 0 {
			t.Logf("generating %s without model info JSON", name)
		} else {
			t.Logf("generating %s with the model info JSON from the previous run", name)
		}
		assert.NoErr(t, generator.Process(options))

		for _, file := range []string{name + ".obx.js", "objectbox-model.js", "objectbox-model.json"} {
			assertSameAsExpected(t, filepath.Join(tempDir, file), filepath.Join(testDir, file+".expected"))
		}
	}
}

func copyFile(t *testing.T, sourceFile, targetFile string) {
	data, err := os.ReadFile(sourceFile)
	assert.NoErr(t, err)
	assert.NoErr(t, os.WriteFile(targetFile, data, 0600))
}

func assertSameAsExpected(t *testing.T, file, expectedFile string) {
	content, err := os.ReadFile(file)
	assert.NoErr(t, err)

	if *updateExpected {
		assert.NoErr(t, os.WriteFile(expectedFile, content, 0644))
	}

	contentExpected, err := os.ReadFile(expectedFile)
	assert.NoErr(t, err)

	// Normalize line endings for cross-platform comparison.
	content = bytes.ReplaceAll(content, []byte("\r\n"), []byte("\n"))
	contentExpected = bytes.ReplaceAll(contentExpected, []byte("\r\n"), []byte("\n"))

	if !bytes.Equal(content, contentExpected) {
		assert.Failf(t, "generated file %s is not the same as %s\ngenerated content:\n%s",
			file, expectedFile, string(content))
	}
}
