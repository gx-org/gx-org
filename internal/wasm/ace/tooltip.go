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

package ace

import "syscall/js"

// HoverProvider returns the tooltip to display when the mouse rests over the text
// at a row and a column (zero-based) of the document. The column counts UTF-16
// code units, like in a Javascript string.
// The tooltip displays content, a DOM node, until the mouse leaves rng.
// The last value is false if there is no tooltip to display.
type HoverProvider func(row, column int) (rng Range, content js.Value, ok bool)

// SetHoverProvider displays a tooltip when the mouse rests over the text of the editor.
func (ed *Editor) SetHoverProvider(provider HoverProvider) {
	tooltip := js.Global().Get("ace").Call("require", "ace/tooltip").Get("HoverTooltip").New()
	// ACE positions the tooltip with coordinates relative to the viewport:
	// fix the tooltip to the viewport so that it stays next to the text
	// when the page is scrolled.
	tooltip.Call("getElement").Get("style").Set("position", "fixed")
	tooltip.Call("setDataProvider", js.FuncOf(func(this js.Value, args []js.Value) any {
		event, editor := args[0], args[1]
		pos := event.Call("getDocumentPosition")
		rng, content, ok := provider(pos.Get("row").Int(), pos.Get("column").Int())
		if !ok {
			tooltip.Call("hide")
			return nil
		}
		// ACE does not display the tooltip if the mouse has moved since the event.
		tooltip.Call("showForRange", editor, rng.jsValue(), content, event)
		return nil
	}))
	tooltip.Call("addToEditor", ed.Value)
}
