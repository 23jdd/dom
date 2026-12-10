//go:build js && wasm

package dom

import (
	"strings"
)

func (e Element) Group() Element { return e.Class("go-dom-group") }
func (e Element) Peer() Element  { return e.Class("go-dom-peer") }
func (e Element) css(name, value string) Element {
	e.value.Get("style").Call("setProperty", name, value)
	return e
}

// UnsafeCSS is the explicit escape hatch for CSS not covered by the typed API.
func (e Element) UnsafeCSS(name, value string) Element { return e.css(name, value) }
func (e Element) GetCSS(name string) string {
	if value := e.value.Get("style").Call("getPropertyValue", name).String(); value != "" {
		return value
	}
	if !styleIDs.IsUndefined() {
		if id := styleIDs.Call("get", e.value); !id.IsUndefined() {
			if owner := styleOwners[id.String()]; owner != nil {
				rules := owner.sheet.Get("sheet").Get("cssRules")
				for i := 0; i < rules.Length(); i++ {
					rule := rules.Index(i)
					if rule.Get("type").Int() == 1 && rule.Get("selectorText").String() == "[data-go-dom-style=\""+id.String()+"\"]" {
						return rule.Get("style").Call("getPropertyValue", name).String()
					}
				}
			}
		}
	}
	return ""
}
func (e Element) RemoveCSS(name string) Element {
	e.value.Get("style").Call("removeProperty", name)
	if !styleIDs.IsUndefined() {
		if id := styleIDs.Call("get", e.value); !id.IsUndefined() {
			if owner := styleOwners[id.String()]; owner != nil {
				filtered := Styles()
				for _, d := range owner.style.declarations {
					if d.name != name {
						filtered = filtered.css(d.name, d.value)
					}
				}
				filtered.rules = owner.style.rules
				filtered.animations = owner.style.animations
				owner.style = filtered
				owner.sheet.Set("textContent", filtered.render("[data-go-dom-style=\""+id.String()+"\"]"))
			}
		}
	}
	return e
}
func (e Element) Class(names ...string) Element {
	for _, name := range names {
		for _, token := range strings.Fields(name) {
			e.value.Get("classList").Call("add", token)
		}
	}
	return e
}
func (e Element) RemoveClass(names ...string) Element {
	for _, name := range names {
		for _, token := range strings.Fields(name) {
			e.value.Get("classList").Call("remove", token)
		}
	}
	return e
}
func (e Element) HasClass(name string) bool {
	return e.value.Get("classList").Call("contains", name).Bool()
}
func (e Element) ToggleClass(name string, force ...bool) Element {
	if len(force) == 0 {
		e.value.Get("classList").Call("toggle", name)
	} else {
		e.value.Get("classList").Call("toggle", name, force[0])
	}
	return e
}
