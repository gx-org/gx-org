// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package code

import (
	"strings"
	"testing"

	"github.com/gx-org/gx/build/builder"
	"github.com/gx-org/gx/build/ir"
	"github.com/gx-org/gx/stdlib"
)

func TestSourceOffset(t *testing.T) {
	tests := []struct {
		src         string
		row, column int
		want        int
		wantOk      bool
	}{
		{src: "ab\ncd", row: 0, column: 0, want: 0, wantOk: true},
		{src: "ab\ncd", row: 0, column: 2, want: 2, wantOk: true},
		{src: "ab\ncd", row: 1, column: 0, want: 3, wantOk: true},
		{src: "ab\ncd", row: 1, column: 2, want: 5, wantOk: true},
		{src: "ab\ncd", row: 0, column: 3},
		{src: "ab\ncd", row: 2, column: 0},
		{src: "ab\ncd", row: -1, column: 0},
		{src: "ab\ncd", row: 0, column: -1},
		// é is 2 bytes and 1 UTF-16 code unit, 😀 is 4 bytes and 2 UTF-16 code units.
		{src: "é😀x\ny", row: 0, column: 1, want: 2, wantOk: true},
		{src: "é😀x\ny", row: 0, column: 3, want: 6, wantOk: true},
		{src: "é😀x\ny", row: 0, column: 4, want: 7, wantOk: true},
		{src: "é😀x\ny", row: 1, column: 1, want: 9, wantOk: true},
		{src: "é😀x\ny", row: 0, column: 5},
	}
	for _, test := range tests {
		got, gotOk := sourceOffset(test.src, test.row, test.column)
		if got != test.want || gotOk != test.wantOk {
			t.Errorf("sourceOffset(%q, %d, %d) = %d, %t; want %d, %t", test.src, test.row, test.column, got, gotOk, test.want, test.wantOk)
		}
	}
}

// cursor marks the offset passed to hoverToken in the tests.
const cursor = "‸"

func TestHoverToken(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{src: "‸package main", want: "package"},
		{src: "package ‸main", want: "main"},
		{src: "package ma‸in", want: "main"},
		{src: "package main‸\n", want: "main"},
		{src: "package main‸", want: "main"},
		{src: `import "ma‸th"`, want: `"math"`},
		{src: "x := math‸.Pi", want: "math"},
		{src: "x := math.‸Pi", want: "Pi"},
		{src: "x := 4‸2", want: "42"},
		{src: "x‸ := 1", want: "x"},
		{src: "x :‸= 1"},
		{src: "f(‸ x)"},
		{src: "a +‸ b"},
		{src: "x := 1\n‸\ty := 2"},
		{src: "// comm‸ent\nx := 1"},
		{src: "/* é😀 */ ‸x", want: "x"},
		{src: "‸"},
	}
	for _, test := range tests {
		offset := strings.Index(test.src, cursor)
		src := strings.Replace(test.src, cursor, "", 1)
		start, end, ok := hoverToken(src, offset)
		got := src[start:end]
		if got != test.want || ok != (test.want != "") {
			t.Errorf("hoverToken(%q) = %q, %t; want %q", test.src, got, ok, test.want)
		}
	}
}

func buildFile(t *testing.T, src string) *ir.File {
	t.Helper()
	pkg := builder.New(stdlib.Importer()).NewIncrementalPackage("main")
	if err := pkg.Build(src); err != nil {
		t.Fatalf("cannot build:\n%s\nerror: %v", src, err)
	}
	file := sourceFile(pkg.IR())
	if file == nil {
		t.Fatalf("no source file in the package built from:\n%s", src)
	}
	return file
}

func TestSourceFile(t *testing.T) {
	if file := sourceFile(nil); file != nil {
		t.Errorf("sourceFile(nil) = %v, want nil", file)
	}
	file := buildFile(t, "package main\n")
	if got := file.Src.Name.Name; got != "main" {
		t.Errorf("sourceFile returned the file of package %q, want main", got)
	}
}

const hoverSrc = `// Package main is a test.
package main

/* é😀 */ import "math"

func Main() float32 {
	return math.Pi
}
`

func TestHoverAt(t *testing.T) {
	file := buildFile(t, hoverSrc)
	tests := []struct {
		row, column int
		wantToken   string
		wantInfo    string
		wantDoc     string
	}{
		{row: 1, column: 0, wantToken: "package", wantInfo: "package main", wantDoc: "Package main is a test."},
		{row: 1, column: 10, wantToken: "main", wantInfo: "package main", wantDoc: "Package main is a test."},
		// The column counts UTF-16 code units (😀 is 2 units).
		{row: 3, column: 18, wantToken: `"math"`, wantInfo: `import "math"`},
		{row: 6, column: 8, wantToken: "math", wantInfo: `import "math"`},
		// Between "math" and ".": the token ending at the position.
		{row: 6, column: 12, wantToken: "math", wantInfo: `import "math"`},
		// In a comment.
		{row: 0, column: 5},
		// Before the indentation.
		{row: 6, column: 0},
		// A keyword without hover information.
		{row: 6, column: 3},
		// Outside of the source.
		{row: 9, column: 0},
		{row: 1, column: 20},
	}
	for _, test := range tests {
		info, start, end, ok := hoverAt(file, hoverSrc, test.row, test.column)
		if ok != (test.wantInfo != "") {
			t.Errorf("hoverAt(%d, %d) returned %t with symbol info %q, want %t", test.row, test.column, ok, info.SymbolInfo, !ok)
			continue
		}
		if !ok {
			continue
		}
		if got := hoverSrc[start:end]; got != test.wantToken {
			t.Errorf("hoverAt(%d, %d) returned token %q, want %q", test.row, test.column, got, test.wantToken)
		}
		if info.SymbolInfo != test.wantInfo {
			t.Errorf("hoverAt(%d, %d) returned symbol info %q, want %q", test.row, test.column, info.SymbolInfo, test.wantInfo)
		}
		if info.Documentation != test.wantDoc {
			t.Errorf("hoverAt(%d, %d) returned documentation %q, want %q", test.row, test.column, info.Documentation, test.wantDoc)
		}
	}
}

func TestHoverAtWrongSource(t *testing.T) {
	file := buildFile(t, hoverSrc)
	if info, _, _, ok := hoverAt(file, "package main\n", 0, 0); ok {
		t.Errorf("hoverAt returned symbol info %q for source code which has not been compiled", info.SymbolInfo)
	}
}
