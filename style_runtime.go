//go:build js && wasm

package dom

import (
	"strconv"
	"syscall/js"
)

type styleOwner struct {
	target, sheet js.Value
	style         Style
	release       func()
}

var styleOwners = map[string]*styleOwner{}
var nextStyleID uint64
var styleIDs js.Value

func ownerFor(e Element) *styleOwner {
	if styleIDs.IsUndefined() {
		styleIDs = js.Global().Get("WeakMap").New()
	}
	if id := styleIDs.Call("get", e.value); !id.IsUndefined() {
		if owner := styleOwners[id.String()]; owner != nil {
			return owner
		}
	}
	nextStyleID++
	id := strconv.FormatUint(nextStyleID, 10)
	sheet := document().Call("createElement", "style")
	sheet.Call("setAttribute", "data-go-dom-sheet", id)
	document().Get("head").Call("appendChild", sheet)
	e.value.Call("setAttribute", "data-go-dom-style", id)
	owner := &styleOwner{target: e.value, sheet: sheet}
	styleOwners[id] = owner
	styleIDs.Call("set", e.value, id)
	var unown CancelFunc
	owner.release = func() {
		if styleOwners[id] == nil {
			return
		}
		if unown != nil {
			unown()
		}
		sheet.Call("remove")
		e.value.Call("removeAttribute", "data-go-dom-style")
		styleIDs.Call("delete", e.value)
		delete(styleOwners, id)
	}
	unown = ownCleanup(e.value, owner.release)
	return owner
}

// SetStyle replaces all managed style declarations, variants and animations.
func (e Element) SetStyle(style Style) Element { ownerFor(e).style = Styles(); return e.Apply(style) }

// ClearStyles removes only managed CSS resources; event listeners are retained.
func (e Element) ClearStyles() Element {
	if !styleIDs.IsUndefined() {
		if id := styleIDs.Call("get", e.value); !id.IsUndefined() {
			if owner := styleOwners[id.String()]; owner != nil {
				owner.release()
			}
		}
	}
	return e
}

// Apply merges typed declarations and conditional rules onto the actual node.
// Managed rules use a per-element attribute selector and the native CSS cascade.
func (e Element) Apply(style Style) Element {
	owner := ownerFor(e)
	owner.style = owner.style.Apply(style)
	id := styleIDs.Call("get", e.value).String()
	owner.sheet.Set("textContent", owner.style.render("[data-go-dom-style=\""+id+"\"]"))
	return e
}
