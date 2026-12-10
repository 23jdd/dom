//go:build js && wasm

package dom

import "syscall/js"

// Event wraps the original browser event. Use JSValue for additional fields.
type Event struct{ value js.Value }

func (e Event) JSValue() js.Value { return e.value }
func (e Event) Type() string      { return e.value.Get("type").String() }
func (e Event) Target() Element   { return Wrap(e.value.Get("target")) }

// CurrentTarget is meaningful only during the synchronous handler.
func (e Event) CurrentTarget() Element    { return Wrap(e.value.Get("currentTarget")) }
func (e Event) PreventDefault()           { e.value.Call("preventDefault") }
func (e Event) StopPropagation()          { e.value.Call("stopPropagation") }
func (e Event) StopImmediatePropagation() { e.value.Call("stopImmediatePropagation") }
func (e Event) DefaultPrevented() bool    { return e.value.Get("defaultPrevented").Bool() }
func (e Event) Key() string               { return e.value.Get("key").String() }
func (e Event) Code() string              { return e.value.Get("code").String() }
func (e Event) Button() int               { return e.value.Get("button").Int() }
func (e Event) ClientX() float64          { return e.value.Get("clientX").Float() }
func (e Event) ClientY() float64          { return e.value.Get("clientY").Float() }
func (e Event) CtrlKey() bool             { return e.value.Get("ctrlKey").Bool() }
func (e Event) ShiftKey() bool            { return e.value.Get("shiftKey").Bool() }
func (e Event) AltKey() bool              { return e.value.Get("altKey").Bool() }
func (e Event) MetaKey() bool             { return e.value.Get("metaKey").Bool() }

type ListenerOptions struct{ Capture, Passive, Once bool }

// CancelFunc is idempotent and removes the listener before releasing its js.Func.
type CancelFunc func()
type eventListener struct {
	id       uint64
	target   js.Value
	name     string
	callback js.Func
	capture  bool
	active   bool
}

var listeners = make(map[uint64]*eventListener)
var nextListenerID uint64

func (l *eventListener) cancel() {
	if !l.active {
		return
	}
	l.active = false
	l.target.Call("removeEventListener", l.name, l.callback, l.capture)
	l.callback.Release()
	delete(listeners, l.id)
}
func listen(target js.Value, name string, handler func(Event), options ...ListenerOptions) CancelFunc {
	if handler == nil {
		panic("dom: nil event handler")
	}
	if len(options) > 1 {
		panic("dom: expected at most one ListenerOptions")
	}
	var opt ListenerOptions
	if len(options) == 1 {
		opt = options[0]
	}
	nextListenerID++
	l := &eventListener{id: nextListenerID, target: target, name: name, capture: opt.Capture, active: true}
	l.callback = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if !l.active {
			return nil
		}
		// Release before calling the handler, including for reentrant dispatch.
		if opt.Once {
			l.cancel()
		}
		handler(Event{value: args[0]})
		return nil
	})
	listeners[l.id] = l
	target.Call("addEventListener", name, l.callback, map[string]any{
		"capture": opt.Capture, "passive": opt.Passive, "once": opt.Once,
	})
	return l.cancel
}

// Listen returns a cancellation function for independent listener lifetimes.
func (e Element) Listen(name string, handler func(Event), options ...ListenerOptions) CancelFunc {
	return listen(e.value, name, handler, options...)
}

// On attaches a listener owned by this DOM subtree and returns the element.
func (e Element) On(name string, handler func(Event), options ...ListenerOptions) Element {
	e.Listen(name, handler, options...)
	return e
}
func (e Element) Onclick(handler func(Event)) Element       { return e.On("click", handler) }
func (e Element) Oninput(handler func(Event)) Element       { return e.On("input", handler) }
func (e Element) Onchange(handler func(Event)) Element      { return e.On("change", handler) }
func (e Element) Onsubmit(handler func(Event)) Element      { return e.On("submit", handler) }
func (e Element) Onkeydown(handler func(Event)) Element     { return e.On("keydown", handler) }
func (e Element) Onkeyup(handler func(Event)) Element       { return e.On("keyup", handler) }
func (e Element) Onfocus(handler func(Event)) Element       { return e.On("focus", handler) }
func (e Element) Onblur(handler func(Event)) Element        { return e.On("blur", handler) }
func (e Element) Onscroll(handler func(Event)) Element      { return e.On("scroll", handler) }
func (e Element) Onpointerdown(handler func(Event)) Element { return e.On("pointerdown", handler) }
func (e Element) Onpointerup(handler func(Event)) Element   { return e.On("pointerup", handler) }
func (e Element) Onpointermove(handler func(Event)) Element { return e.On("pointermove", handler) }

func (e Element) Dispatch(name string) Element {
	e.value.Call("dispatchEvent", js.Global().Get("Event").New(name, map[string]any{"bubbles": true, "cancelable": true}))
	return e
}
