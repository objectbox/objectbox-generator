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
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/objectbox/objectbox-generator/v4/internal/generator"
	jsgenerator "github.com/objectbox/objectbox-generator/v4/internal/generator/js"
	"github.com/objectbox/objectbox-generator/v4/test/assert"
)

// TestGenerateAgainIsStable checks that a second generator run, which reads the model JSON written by the first run,
// produces the same outputs; e.g. relation IDs and targets are then resolved from the stored model
// instead of being newly assigned.
// The generated code itself is checked by running it (jsruntime_test.go, jsdb_test.go) and by linting (jslint_test.go)
// instead of comparing it to golden files.
func TestGenerateAgainIsStable(t *testing.T) {
	for _, name := range []string{"relations", "typeful"} {
		t.Run(name, func(t *testing.T) {
			var tempDir = t.TempDir()
			var sourceFile = filepath.Join(tempDir, name+".fbs")
			copyFile(t, filepath.Join("testdata", name, name+".fbs"), sourceFile)
			var options = generator.Options{
				ModelInfoFile: generator.ModelInfoFile(tempDir),
				Rand:          rand.New(rand.NewSource(0)),
				CodeGenerator: &jsgenerator.JSGenerator{},
				InPath:        sourceFile,
				OutPath:       tempDir,
			}
			var outputs = []string{name + ".obx.js", "objectbox-model.js", "objectbox-model.json"}

			assert.NoErr(t, generator.Process(options))
			var firstRun = make(map[string][]byte)
			for _, file := range outputs {
				content, err := os.ReadFile(filepath.Join(tempDir, file))
				assert.NoErr(t, err)
				firstRun[file] = content
			}

			assert.NoErr(t, generator.Process(options))
			for _, file := range outputs {
				content, err := os.ReadFile(filepath.Join(tempDir, file))
				assert.NoErr(t, err)
				if !bytes.Equal(content, firstRun[file]) {
					assert.Failf(t, "%s differs after the second generator run\nfirst run:\n%s\nsecond run:\n%s",
						file, firstRun[file], content)
				}
			}
		})
	}
}

// TestRelationTargetInOtherFile checks that a relation to an entity from another .fbs file is rejected:
// the generated binding would reference the target class without importing it.
// The target's file is processed first, so the model merge doesn't fail already (e.g. for standalone relations).
func TestRelationTargetInOtherFile(t *testing.T) {
	var schemasA = map[string]string{
		"A.b":  "table A {\n    id: ulong;\n    /// objectbox:relation=B\n    b: ulong;\n}\n",
		"A.bs": "/// objectbox:relation(to=B, name=bs)\ntable A {\n    id: ulong;\n}\n",
	}
	for relation, schemaA := range schemasA {
		t.Run(relation, func(t *testing.T) {
			var tempDir = t.TempDir()
			assert.NoErr(t, os.WriteFile(filepath.Join(tempDir, "a.fbs"), []byte("table B {\n    id: ulong;\n}\n"), 0600))
			assert.NoErr(t, os.WriteFile(filepath.Join(tempDir, "b.fbs"), []byte(schemaA), 0600))

			var err = generator.Process(generator.Options{
				ModelInfoFile: generator.ModelInfoFile(tempDir),
				Rand:          rand.New(rand.NewSource(0)),
				CodeGenerator: &jsgenerator.JSGenerator{},
				InPath:        tempDir,
				OutPath:       tempDir,
			})
			if err == nil || !strings.Contains(err.Error(), "relation target B of "+relation+" ") {
				assert.Failf(t, "expected an error about the relation target of %s, got: %v", relation, err)
			}
		})
	}
}

func copyFile(t *testing.T, sourceFile, targetFile string) {
	data, err := os.ReadFile(sourceFile)
	assert.NoErr(t, err)
	assert.NoErr(t, os.WriteFile(targetFile, data, 0600))
}
