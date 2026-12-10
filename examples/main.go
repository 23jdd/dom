//go:build js && wasm

package main

import (
	"fmt"

	"github.com/23jdd/dom"
	"github.com/23jdd/dom/style"
)

func main() {
	style.FromString(`
		* { box-sizing: border-box; }
		body { margin: 0; background: #f1f5f9; color: #0f172a; font-family: system-ui, sans-serif; }
		button, a { font: inherit; }
		button { border: 0; }
		.btn:hover { filter: brightness(.94); }
		a { color: #2563eb; }
	`)
	count := 0

	label := dom.Span().Id("count").Text("计数：0")
	button := dom.Button().Id("increment").Text("增加计数").Class("btn").
		Px4().Py2().Bg(dom.Blue).TextColor(dom.White).RoundedMD().CursorPointer().
		Onclick(func(dom.Event) { count++; label.Text(fmt.Sprintf("计数：%d", count)) })
	outlet := dom.Div().Id("outlet")
	link := func(text, path string) dom.Element {
		return dom.A().Text(text).Href(path).Onclick(func(e dom.Event) {
			// Preserve new-tab gestures and modified browser clicks.
			if e.Button() != 0 || e.CtrlKey() || e.MetaKey() || e.ShiftKey() || e.AltKey() {
				return
			}
			e.PreventDefault()
			if err := dom.Navigate(path); err != nil {
				fmt.Println(err)
			}
		})
	}
	dom.Body().Children(
		dom.Main().Flex().FlexCol().Gap4().P6().Bg(dom.White).RoundedXL().ShadowMD().
			MaxW(dom.Px(640)).Mx6().My8().Children(
			dom.H1().Text("Go WASM DOM").M0(),
			dom.P().Text("使用 Go 链式操作真实 DOM。").M0(),
			dom.Div().Flex().ItemsCenter().Gap4().Children(button, label),
			dom.Nav().Flex().Gap4().Children(link("首页", "/"), link("用户 123", "/users/123")),
			outlet,
		),
	)
	dom.MountRoutes(outlet,
		dom.Route{Path: "/", View: func() dom.Element { return dom.P().Text("这是首页") }},
		dom.Route{Path: "/users/:id", View: func() dom.Element {
			return dom.P().Text("当前用户：" + dom.UseParams()["id"])
		}},
		dom.Route{Path: "/*path", View: func() dom.Element { return dom.P().Text("页面不存在") }},
	)
	dom.Body().Children(styleShowcase())
	select {}
}
