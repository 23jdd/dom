//go:build js && wasm

package style

import (
	"github.com/23jdd/dom"
	"syscall/js"
	"testing"
	"time"
)

func TestInlineAndExternalStyles(t *testing.T) {
	inline := FromString(".inline-test { color: rgb(10, 20, 30); }")
	t.Cleanup(inline.Remove)
	node := dom.Div().Class("inline-test")
	dom.Body().Children(node)
	t.Cleanup(node.Remove)
	color := func() string { return js.Global().Call("getComputedStyle", node.JSValue()).Get("color").String() }
	if color() != "rgb(10, 20, 30)" {
		t.Fatalf("inline CSS not applied: %s", color())
	}
	inline.Remove()
	if color() == "rgb(10, 20, 30)" {
		t.Fatal("inline stylesheet was not removed")
	}
	loaded := make(chan bool, 1)
	external := From("/test.style").On("load", func(dom.Event) { loaded <- true }).On("error", func(dom.Event) { loaded <- false })
	t.Cleanup(external.Remove)
	select {
	case ok := <-loaded:
		if !ok {
			t.Fatal("external stylesheet failed to load")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("external stylesheet timed out")
	}
	if color() != "rgb(40, 50, 60)" {
		t.Fatalf("external CSS not applied: %s", color())
	}
}
