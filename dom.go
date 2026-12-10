//go:build js && wasm

package dom

import "syscall/js"

func document() js.Value { return js.Global().Get("document") }

// Element wraps a DOM node. Copies refer to the same underlying node.
// A missing selector returns an empty Element; check Exists before using it.
type Element struct{ value js.Value }

func Wrap(value js.Value) Element   { return Element{value: value} }
func (e Element) JSValue() js.Value { return e.value }
func (e Element) Exists() bool      { return !e.value.IsNull() && !e.value.IsUndefined() }

func Id(id string) Element          { return Wrap(document().Call("getElementById", id)) }
func Query(selector string) Element { return Wrap(document().Call("querySelector", selector)) }
func QueryAll(selector string) []Element {
	return elements(document().Call("querySelectorAll", selector))
}

// Tag and Class return snapshots, rather than live HTMLCollections.
func Tag(name string) []Element   { return elements(document().Call("getElementsByTagName", name)) }
func Class(name string) []Element { return elements(document().Call("getElementsByClassName", name)) }
func Body() Element               { return Wrap(document().Get("body")) }
func Head() Element               { return Wrap(document().Get("head")) }

// GetElementById preserves the original raw-JavaScript API. Prefer Id.
func GetElementById(id string) js.Value { return Id(id).JSValue() }

func elements(list js.Value) []Element {
	result := make([]Element, list.Length())
	for i := range result {
		result[i] = Wrap(list.Index(i))
	}
	return result
}

func Create(tag string) Element { return Wrap(document().Call("createElement", tag)) }
func CreateNS(namespace, tag string) Element {
	return Wrap(document().Call("createElementNS", namespace, tag))
}
func Text(text string) Element                  { return Wrap(document().Call("createTextNode", text)) }
func (e Element) Query(selector string) Element { return Wrap(e.value.Call("querySelector", selector)) }
func (e Element) QueryAll(selector string) []Element {
	return elements(e.value.Call("querySelectorAll", selector))
}
func (e Element) Parent() Element       { return Wrap(e.value.Get("parentElement")) }
func (e Element) ChildNodes() []Element { return elements(e.value.Get("childNodes")) }
func (e Element) Contains(child Element) bool {
	return child.Exists() && e.value.Call("contains", child.value).Bool()
}
func (e Element) Matches(selector string) bool    { return e.value.Call("matches", selector).Bool() }
func (e Element) Closest(selector string) Element { return Wrap(e.value.Call("closest", selector)) }

// Children appends nodes, preserving existing children. Nodes are moved, not cloned.
func (e Element) Children(children ...Element) Element {
	for _, child := range children {
		if child.Exists() {
			e.value.Call("appendChild", child.value)
		}
	}
	return e
}
func (e Element) Prepend(children ...Element) Element {
	args := make([]any, 0, len(children))
	for _, child := range children {
		if child.Exists() {
			args = append(args, child.value)
		}
	}
	e.value.Call("prepend", args...)
	return e
}
func (e Element) ReplaceChildren(children ...Element) Element {
	// Preserve callbacks on nodes being moved out of the old subtree.
	for _, child := range children {
		if child.Exists() {
			child.Detach()
		}
	}
	e.Clear()
	return e.Children(children...)
}

// Clear removes children and releases the listeners owned by those subtrees.
func (e Element) Clear() Element {
	e.disposeTree(false)
	e.value.Set("textContent", "")
	return e
}

// Detach removes the node without releasing listeners, so it can be reused.
func (e Element) Detach() Element {
	if e.Exists() {
		parent := e.value.Get("parentNode")
		if !parent.IsNull() && !parent.IsUndefined() {
			parent.Call("removeChild", e.value)
		}
	}
	return e
}

// Remove releases listeners on this node and its descendants, then detaches it.
func (e Element) Remove() { e.Dispose(); e.Detach() }

// Dispose releases managed listeners and styles without removing the node.
func (e Element) Dispose() {
	e.disposeTree(true)
}
func (e Element) disposeTree(includeSelf bool) {
	if !e.Exists() {
		return
	}
	for id, cleanup := range cleanups {
		if (includeSelf || !e.value.Equal(cleanup.target)) && within(e.value, cleanup.target) {
			delete(cleanups, id)
			cleanup.fn()
		}
	}
	for _, listener := range listeners {
		if (includeSelf || !e.value.Equal(listener.target)) && within(e.value, listener.target) {
			listener.cancel()
		}
	}
}

func (e Element) Id(id string) Element { return e.Attr("id", id) }
func (e Element) Attr(name, value string) Element {
	e.value.Call("setAttribute", name, value)
	return e
}
func (e Element) GetAttr(name string) (string, bool) {
	value := e.value.Call("getAttribute", name)
	if value.IsNull() {
		return "", false
	}
	return value.String(), true
}
func (e Element) RemoveAttr(name string) Element      { e.value.Call("removeAttribute", name); return e }
func (e Element) HasAttr(name string) bool            { return e.value.Call("hasAttribute", name).Bool() }
func (e Element) Prop(name string, value any) Element { e.value.Set(name, value); return e }
func (e Element) GetProp(name string) js.Value        { return e.value.Get(name) }
func (e Element) Value(value string) Element          { return e.Prop("value", value) }
func (e Element) GetValue() string                    { return e.value.Get("value").String() }
func (e Element) Checked(value bool) Element          { return e.Prop("checked", value) }
func (e Element) IsChecked() bool                     { return e.value.Get("checked").Bool() }
func (e Element) Disabled(value bool) Element         { return e.Prop("disabled", value) }
func (e Element) Href(value string) Element           { return e.Attr("href", value) }
func (e Element) Src(value string) Element            { return e.Attr("src", value) }
func (e Element) Type(value string) Element           { return e.Attr("type", value) }
func (e Element) Placeholder(value string) Element    { return e.Attr("placeholder", value) }
func (e Element) Text(text string) Element            { e.Clear(); e.value.Set("textContent", text); return e }
func (e Element) GetText() string                     { return e.value.Get("textContent").String() }

// HTML inserts trusted HTML. Use Text for untrusted strings.
func (e Element) HTML(html string) Element { e.Clear(); e.value.Set("innerHTML", html); return e }
func (e Element) GetHTML() string          { return e.value.Get("innerHTML").String() }
func (e Element) Focus() Element           { e.value.Call("focus"); return e }
func (e Element) Blur() Element            { e.value.Call("blur"); return e }
func (e Element) Click() Element           { e.value.Call("click"); return e }
