// Copyright 2025 Google LLC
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

package codefmt

import (
	"fmt"
	"html"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

type Formatter struct {
	lexer chroma.Lexer
	fmt   *chromahtml.Formatter
	style *chroma.Style
}

// classPrefix is the prefix of the CSS classes highlighting the code (see res/chroma.css).
const classPrefix = "chroma_"

func Go() *Formatter {
	return newFormatter(lexers.Go)
}

func newFormatter(lexer chroma.Lexer) *Formatter {
	return &Formatter{
		lexer: lexer,
		fmt: chromahtml.New(
			chromahtml.Standalone(false),
			chromahtml.WithClasses(true),
			chromahtml.ClassPrefix(classPrefix),
		),
		style: styles.Get("xcode"),
	}
}

func defaultFormat(s string) string {
	s = strings.ReplaceAll(s, "\t", "    ")
	s = strings.ReplaceAll(s, " ", "\u00a0")
	s = html.EscapeString(s)
	return s
}

func (ft Formatter) Format(src string) string {
	it, err := ft.lexer.Tokenise(nil, src)
	if err != nil {
		fmt.Printf("cannot tokenise source code: %v\nSource:\n%s", err.Error(), src)
		return defaultFormat(src)
	}
	var w strings.Builder
	if err := ft.fmt.Format(&w, ft.style, it); err != nil {
		fmt.Printf("cannot tokenise source code: %v\nSource:\n%s", err.Error(), src)
		return defaultFormat(src)
	}
	return w.String()
}

// Span is a piece of source code highlighted by a CSS class.
type Span struct {
	// Class highlighting the text. Empty if the text is not highlighted.
	Class string
	// Text of the source code.
	Text string
}

// Spans splits source code into spans highlighted with the same CSS classes as Format.
// Contrary to Format, it does not generate HTML: the spans can be inserted in
// the DOM as text.
func (ft Formatter) Spans(src string) []Span {
	it, err := ft.lexer.Tokenise(nil, src)
	if err != nil {
		fmt.Printf("cannot tokenise source code: %v\nSource:\n%s", err.Error(), src)
		return []Span{{Text: src}}
	}
	var spans []Span
	for tok := it(); tok != chroma.EOF; tok = it() {
		spans = append(spans, Span{Class: class(tok.Type), Text: tok.Value})
	}
	// The lexer adds a new line at the end of the source code if there is none.
	if last := len(spans) - 1; last >= 0 && !strings.HasSuffix(src, "\n") {
		spans[last].Text = strings.TrimSuffix(spans[last].Text, "\n")
		if spans[last].Text == "" {
			spans = spans[:last]
		}
	}
	return spans
}

// class returns the CSS class of a type of token, like the chroma HTML formatter.
func class(tt chroma.TokenType) string {
	for ; tt != 0; tt = tt.Parent() {
		if cls, ok := chroma.StandardTypes[tt]; ok {
			if cls == "" {
				return ""
			}
			return classPrefix + cls
		}
	}
	if cls := chroma.StandardTypes[tt]; cls != "" {
		return classPrefix + cls
	}
	return ""
}
