//go:build js && wasm

package dom

import (
	"strings"
	"syscall/js"
	"testing"
)

func computed(e Element, property string) string {
	return js.Global().Call("getComputedStyle", e.value).Call("getPropertyValue", property).String()
}

func TestConditionalStyleCascade(t *testing.T) {
	root := fixture(t)
	button := Button().Bg(White).FocusStyle(func(s Style) Style { return s.Bg(Blue) }).DisabledStyle(func(s Style) Style { return s.Opacity(.4) })
	root.Children(button)
	if computed(button, "background-color") != "rgb(255, 255, 255)" {
		t.Fatal("base style was not applied")
	}
	button.Focus()
	if computed(button, "background-color") != "rgb(59, 130, 246)" {
		t.Fatal("focus did not override base style")
	}
	button.Bg(Red) // updating the base must preserve the active conditional rule
	if computed(button, "background-color") != "rgb(59, 130, 246)" {
		t.Fatal("base update erased focus variant")
	}
	button.Blur().Disabled(true)
	if computed(button, "opacity") != "0.4" {
		t.Fatal("disabled variant not applied")
	}
	button.Disabled(false)
	if computed(button, "opacity") != "1" {
		t.Fatal("disabled variant did not revert")
	}
	button.Media(ViewportMin(Px(0)), func(s Style) Style { return s.P6() }).Media(ViewportMin(Px(100000)), func(s Style) Style { return s.P8() })
	if computed(button, "padding-top") != "24px" {
		t.Fatal("media rule did not match/revert correctly", computed(button, "padding-top"))
	}
}

func TestStyleLifecycleAndReusedWrappers(t *testing.T) {
	root := fixture(t)
	before := len(styleOwners)
	child := Div().Id("styled-child").P4().AnimateSpin().Hover(func(s Style) Style { return s.Bg(Blue) })
	root.Children(child)
	Id("styled-child").P6()
	if len(styleOwners) != before+1 || child.GetCSS("padding") != "1.5rem" {
		t.Fatal("queried wrapper did not share style ownership")
	}
	owner := ownerFor(child)
	if !strings.Contains(owner.sheet.Get("textContent").String(), "@keyframes") {
		t.Fatal("animation definition missing")
	}
	child.Detach()
	if len(styleOwners) != before+1 {
		t.Fatal("Detach removed reusable styles")
	}
	root.Children(child)
	child.RemoveCSS("padding")
	if child.GetCSS("padding") != "" {
		t.Fatal("RemoveCSS retained managed declaration")
	}
	child.Remove()
	child.Remove()
	if len(styleOwners) != before || owner.sheet.Get("isConnected").Bool() {
		t.Fatal("style rules leaked after Remove")
	}
	child.P4() // styling a disposed node must allocate a fresh owner
	child.Dispose()
	if len(styleOwners) != before {
		t.Fatal("restyled node leaked owner")
	}
	conditionalOnly := Div().Hover(func(s Style) Style { return s.P6() })
	t.Cleanup(conditionalOnly.Dispose)
	if conditionalOnly.GetCSS("padding") != "" {
		t.Fatal("GetCSS confused a conditional rule with the base")
	}
	conditionalOnly.SetStyle(Styles().P4())
	if strings.Contains(ownerFor(conditionalOnly).sheet.Get("textContent").String(), ":hover") {
		t.Fatal("SetStyle retained old conditional rules")
	}
	calls := 0
	conditionalOnly.Onclick(func(Event) { calls++ }).ClearStyles().Click()
	if calls != 1 {
		t.Fatal("ClearStyles removed event handlers")
	}
	conditionalOnly.Remove()
}
