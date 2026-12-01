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

//go:build js && wasm

package code

import (
	"fmt"
	"runtime/debug"

	"github.com/gx-org/gx-org/internal/wasm/ace"
	"github.com/gx-org/gx/build/ir"
	"github.com/gx-org/gx/lsp/hover"
	"honnef.co/go/js/dom/v2"
)

// compiledCode is source code with its GX intermediate representation.
type compiledCode struct {
	src  string
	file *ir.File
}

// hoverTooltip returns the tooltip displaying the hover information about
// the code at a row and a column of the editor.
func (cd *Code) hoverTooltip(row, column int) (rng ace.Range, content dom.Node, ok bool) {
	defer func() {
		// The intermediate representation of code with errors may be incomplete:
		// do not display any tooltip rather than crashing.
		if r := recover(); r != nil {
			fmt.Printf("cannot compute hover information: %v\n%s", r, debug.Stack())
			rng, content, ok = ace.Range{}, nil, false
		}
	}()
	last := cd.compiled.Load()
	if last == nil || last.file == nil || last.src != cd.src.editor.Text() {
		// The code in the editor has not been compiled yet.
		return ace.Range{}, nil, false
	}
	info, start, end, ok := hoverAt(last.file, last.src, row, column)
	if !ok {
		return ace.Range{}, nil, false
	}
	return aceRange(last.src, start, end), cd.hoverContent(info), true
}

// hoverContent returns the content of a tooltip displaying hover information.
// The information comes from the code (e.g. documentation comments): it is
// inserted in the DOM as text, without parsing any HTML.
func (cd *Code) hoverContent(info hover.Info) dom.Node {
	doc := cd.gui.Dom().Document()
	root := doc.CreateElement("div")
	root.Class().Add("editor_hover")
	appendCode(doc, root, "editor_hover_symbol", info.SymbolInfo)
	if info.DeclaredBy != "" {
		appendText(doc, root, "editor_hover_declared_by", "Declared by "+info.DeclaredBy)
	}
	if info.Documentation != "" {
		appendText(doc, root, "editor_hover_doc", info.Documentation)
	}
	if info.Snippet != "" {
		appendCode(doc, root, "editor_hover_snippet", info.Snippet)
	}
	return root
}

// appendText appends to parent a div element with some text.
func appendText(doc dom.Document, parent dom.Element, class, text string) {
	appendElement(doc, parent, "div", class).SetTextContent(text)
}

// appendCode appends to parent a pre element with highlighted source code.
func appendCode(doc dom.Document, parent dom.Element, class, src string) {
	pre := appendElement(doc, parent, "pre", "chroma_chroma", class)
	for _, span := range formatter.Spans(src) {
		if span.Class == "" {
			pre.AppendChild(doc.CreateTextNode(span.Text))
			continue
		}
		appendElement(doc, pre, "span", span.Class).SetTextContent(span.Text)
	}
}

// appendElement appends to parent a new element with some CSS classes.
func appendElement(doc dom.Document, parent dom.Element, tag string, classes ...string) dom.Element {
	el := doc.CreateElement(tag)
	for _, class := range classes {
		el.Class().Add(class)
	}
	parent.AppendChild(el)
	return el
}
