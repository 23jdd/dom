//go:build js && wasm

package dom

import (
	"reflect"
	"strings"
	"syscall/js"
	"testing"
	"time"
)

func fixture(t *testing.T) Element {
	t.Helper()
	node := Div()
	Body().Children(node)
	t.Cleanup(node.Remove)
	return node
}

func TestSelectorsAndNodeIdentity(t *testing.T) {
	root := fixture(t)
	child := Span().Id("selector-child").Class("selector-class").Text("hello")
	root.Children(Text("prefix"), child)
	if !Id("selector-child").JSValue().Equal(child.JSValue()) || Query("#selector-child").GetText() != "hello" {
		t.Fatal("selector lost node identity")
	}
	if Id("missing-id").Exists() || Query(".missing-class").Exists() {
		t.Fatal("missing selection must be empty")
	}
	if len(Class("selector-class")) != 1 || len(root.QueryAll("span")) != 1 || len(Tag("span")) < 1 {
		t.Fatal("collection query failed")
	}
	snapshot := Class("selector-class")
	root.Children(Span().Class("selector-class"))
	if len(snapshot) != 1 || len(Class("selector-class")) != 2 {
		t.Fatal("collections must be snapshots")
	}
	if len(root.ChildNodes()) != 3 || !child.Parent().JSValue().Equal(root.JSValue()) {
		t.Fatal("child navigation failed")
	}
	other := Div()
	root.Children(other)
	other.Children(child)
	if !child.Parent().JSValue().Equal(other.JSValue()) || len(root.QueryAll("#selector-child")) != 1 {
		t.Fatal("append must move, not clone")
	}
	if !child.Closest("div").JSValue().Equal(other.JSValue()) || !child.Matches("span.selector-class") {
		t.Fatal("relative selection failed")
	}
}

func TestTextPropertiesAndStyles(t *testing.T) {
	root := fixture(t)
	input := Input().Type("checkbox").Attr("value", "default").Value("current").Checked(true)
	root.Children(input)
	if initial, _ := input.GetAttr("value"); initial != "current" { // checkbox value reflects its attribute
		t.Fatalf("checkbox value attribute = %q", initial)
	}
	textInput := Input().Attr("value", "default").Value("edited")
	if initial, _ := textInput.GetAttr("value"); initial != "default" || textInput.GetValue() != "edited" {
		t.Fatal("attribute/property distinction lost")
	}
	if !input.IsChecked() {
		t.Fatal("checked property missing")
	}
	root.Text("<em>literal</em>")
	if root.Query("em").Exists() || root.GetText() != "<em>literal</em>" {
		t.Fatal("Text parsed markup")
	}
	root.Flex().FlexCol().Gap4().P6().Bg(White).RoundedXL().ShadowMD().Class("one two", "three")
	if root.GetCSS("display") != "flex" || root.GetCSS("gap") != "1rem" || root.GetCSS("padding") != "1.5rem" {
		t.Fatal("spacing or display mismatch")
	}
	if root.GetCSS("border-radius") != "12px" || root.GetCSS("box-shadow") == "" {
		t.Fatal("rounded/shadow missing")
	}
	root.ToggleClass("two", false).RemoveClass("three")
	if !root.HasClass("one") || root.HasClass("two") || root.HasClass("three") {
		t.Fatal("class manipulation failed")
	}
	root.UnsafeCSS("--accent", "purple")
	if root.GetCSS("--accent") != "purple" {
		t.Fatal("custom property failed")
	}
	root.RemoveCSS("--accent")
	if root.GetCSS("--accent") != "" {
		t.Fatal("custom property removal failed")
	}
	root.Children(Svg().Children(Path().Attr("d", "M0 0L1 1")))
	if root.Query("svg").GetProp("namespaceURI").String() != "http://www.w3.org/2000/svg" {
		t.Fatal("SVG namespace missing")
	}
}

func TestEventPropagationCancellationAndOnce(t *testing.T) {
	root := fixture(t)
	button := Button().Text("click")
	root.Children(button)
	var order []string
	root.On("click", func(Event) { order = append(order, "capture") }, ListenerOptions{Capture: true})
	button.Onclick(func(event Event) {
		if !event.Target().JSValue().Equal(button.JSValue()) || !event.CurrentTarget().JSValue().Equal(button.JSValue()) {
			t.Error("event targets are incorrect")
		}
		event.PreventDefault()
		if !event.DefaultPrevented() {
			t.Error("default was not prevented")
		}
		order = append(order, "target")
	})
	stop := root.Listen("click", func(Event) { order = append(order, "bubble") })
	button.Dispatch("click")
	if !reflect.DeepEqual(order, []string{"capture", "target", "bubble"}) {
		t.Fatalf("event order = %v", order)
	}
	stop()
	stop()
	order = nil
	button.Dispatch("click")
	if !reflect.DeepEqual(order, []string{"capture", "target"}) {
		t.Fatalf("cancel failed: %v", order)
	}
	before := len(listeners)
	calls := 0
	button.On("custom", func(Event) { calls++; button.Dispatch("custom") }, ListenerOptions{Once: true})
	button.Dispatch("custom").Dispatch("custom")
	if calls != 1 || len(listeners) != before {
		t.Fatal("Once must release and resist reentrant dispatch")
	}
}

func TestSubtreeCleanupAndReuse(t *testing.T) {
	root := fixture(t)
	before := len(listeners)
	calls := 0
	keep := Button().Onclick(func(Event) { calls++ })
	drop := Button().Onclick(func(Event) { t.Error("removed child listener invoked") })
	root.On("custom", func(Event) {}).Children(keep, Div().Children(drop))
	root.ReplaceChildren(keep)
	if len(listeners) != before+2 {
		t.Fatalf("removed subtree retained callbacks: %d", len(listeners)-before)
	}
	keep.Click().Detach().Click()
	if calls != 2 {
		t.Fatal("Detach must preserve listeners")
	}
	root.Children(keep)
	// A queried wrapper must clean listeners registered through another wrapper.
	keep.Id("cleanup-by-query")
	Id("cleanup-by-query").Remove()
	keep.Click()
	if calls != 2 || len(listeners) != before+1 {
		t.Fatal("Remove did not release queried node")
	}
	root.Dispose()
	root.Dispose()
	if len(listeners) != before {
		t.Fatal("Dispose leaked handlers")
	}
	root.Children(Button().Onclick(func(Event) {})).Text("replace")
	if len(listeners) != before {
		t.Fatal("Text leaked child handlers")
	}
}

func TestRouteMatching(t *testing.T) {
	tests := []struct {
		pattern, path string
		want          map[string]string
		ok            bool
	}{
		{"/", "/", map[string]string{}, true},
		{"/users/:id", "/users/123", map[string]string{"id": "123"}, true},
		{"/users/:id", "/users/%E4%BD%A0%E5%A5%BD/", map[string]string{"id": "你好"}, true},
		{"/users/:id", "/users/a%2Fb", map[string]string{"id": "a/b"}, true},
		{"/files/*rest", "/files/a/b", map[string]string{"rest": "a/b"}, true},
		{"/files/*rest", "/files", map[string]string{"rest": ""}, true},
		{"/users/:id", "/users", nil, false},
		{"/users/:id", "/users/a/b", nil, false},
		{"/users/:id", "/users/%xx", nil, false},
		{"/x/*rest/y", "/x/a/y", nil, false},
	}
	for _, test := range tests {
		got, ok := MatchRoute(test.pattern, test.path)
		if ok != test.ok || !reflect.DeepEqual(got, test.want) {
			t.Errorf("MatchRoute(%q, %q) = %v, %v", test.pattern, test.path, got, ok)
		}
	}
}

func TestNavigationAndRouteLifecycle(t *testing.T) {
	start := UseLocation().Get().Href
	t.Cleanup(func() { _ = Navigate(start, NavigateOptions{Replace: true}) })
	root := fixture(t)
	before := len(listeners)
	if err := Navigate("/users/123?tab=posts#top", NavigateOptions{Replace: true}); err != nil {
		t.Fatal(err)
	}
	stop := MountRoutes(root,
		Route{Path: "/users/:id", View: func() Element { return Button().Text(UseParams()["id"]).Onclick(func(Event) {}) }},
		Route{Path: "/*rest", View: func() Element { return P().Text("fallback") }},
	)
	t.Cleanup(stop)
	var seen []string
	cancel := UseLocation().Subscribe(func(l Location) { seen = append(seen, l.Pathname) })
	t.Cleanup(cancel)
	if root.GetText() != "123" || UseLocation().Get().Query().Get("tab") != "posts" {
		t.Fatal("initial route did not render")
	}
	if err := Navigate("/users/456"); err != nil {
		t.Fatal(err)
	}
	if root.GetText() != "456" || len(listeners) != before+3 {
		t.Fatal("navigation leaked handlers or failed to rerender")
	}
	js.Global().Get("history").Call("back")
	waitFor(t, func() bool { return root.GetText() == "123" })
	js.Global().Get("history").Call("forward")
	waitFor(t, func() bool { return root.GetText() == "456" })
	if err := Navigate("https://example.org/external"); err == nil {
		t.Fatal("cross-origin navigation must fail")
	}
	if err := Navigate("/unknown", NavigateOptions{Replace: true}); err != nil {
		t.Fatal(err)
	}
	if root.GetText() != "fallback" || len(seen) < 5 {
		t.Fatalf("fallback/notifications failed: %v", seen)
	}
	root.Remove() // must unsubscribe router automatically
	cancel()
	stop()
	stop()
	if len(listeners) != before || len(locationObservers) != 0 {
		t.Fatal("route outlet cleanup leaked history listeners")
	}
}

func TestLocationReentrancyAndHash(t *testing.T) {
	start := UseLocation().Get().Href
	t.Cleanup(func() { _ = Navigate(start, NavigateOptions{Replace: true}) })
	var seen []string
	stop := UseLocation().Subscribe(func(l Location) {
		seen = append(seen, l.Pathname+l.Hash)
		if l.Pathname == "/redirect-from" {
			_ = Navigate("/redirect-to", NavigateOptions{Replace: true})
		}
	})
	t.Cleanup(stop)
	if err := Navigate("/redirect-from"); err != nil {
		t.Fatal(err)
	}
	if UseLocation().Get().Pathname != "/redirect-to" {
		t.Fatal("reentrant navigation failed")
	}
	js.Global().Get("location").Set("hash", "observed")
	waitFor(t, func() bool { return strings.HasSuffix(seen[len(seen)-1], "#observed") })
	stop()
	if len(locationObservers) != 0 {
		t.Fatal("location subscription leaked")
	}
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal("browser event did not arrive")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
