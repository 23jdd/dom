//go:build js && wasm

package main

import (
	"github.com/23jdd/dom"
	"time"
)

func styleShowcase() dom.Element {
	card := dom.Styles().P6().Bg(dom.White).Rounded2XL().ShadowMD().FontSans().Border1().BorderColor(dom.RGB(0xe2e8f0))
	action := dom.Button().Text("Hover / focus me").Px5().Py3().Bg(dom.Blue).TextColor(dom.White).RoundedLG().CursorPointer().
		Transition(dom.Transition{Property: dom.PropBackgroundColor, Duration: 180 * time.Millisecond}, dom.Transition{Property: dom.PropScale, Duration: 180 * time.Millisecond}).
		Hover(func(s dom.Style) dom.Style { return s.Bg(dom.RGB(0x1d4ed8)).Scale(1.04) }).
		FocusVisible(func(s dom.Style) dom.Style {
			return s.Outline(dom.Px(3)).OutlineColor(dom.RGB(0x93c5fd)).OutlineOffset(dom.Px(3))
		}).
		DisabledStyle(func(s dom.Style) dom.Style { return s.Opacity(.4).CursorNotAllowed() })
	checkbox := dom.Input().Type("checkbox").Peer().Onchange(func(e dom.Event) { action.Disabled(e.Target().IsChecked()) })
	disable := dom.Label().Flex().ItemsCenter().Gap2().Children(checkbox, dom.Span().Text("Disable button").PeerChecked(func(s dom.Style) dom.Style { return s.TextColor(dom.Blue).FontSemibold() }))
	fade := dom.NewKeyframes(dom.Keyframe{At: dom.Percent(0), Style: dom.Styles().Opacity(0).TranslateY(dom.Px(8))}, dom.Keyframe{At: dom.Percent(100), Style: dom.Styles().Opacity(1).TranslateY(dom.Px(0))})
	tile := func(title string) dom.Element {
		return dom.Div().Apply(card).MinH(dom.Px(170)).Flex().FlexCol().Gap4().Children(dom.H3().Text(title).M0().TextLG().FontSemibold())
	}
	first := tile("States & transitions").Children(action, disable)
	second := tile("Gradient & mask").Children(dom.Div().H24().RoundedLG().BgLinear(dom.Deg(135)).GradientFrom(dom.RGB(0x6366f1)).GradientVia(dom.RGB(0xec4899)).GradientTo(dom.RGB(0xf59e0b)).
		MaskImage(dom.LinearGradient(dom.Deg(90), dom.Stop(dom.Transparent), dom.StopAt(dom.White, dom.Percent(20)), dom.StopAt(dom.White, dom.Percent(80)), dom.Stop(dom.Transparent))))
	third := tile("Transform & filters").Group().Children(dom.Div().Size16().RoundedXL().Bg(dom.Blue).Transform(dom.Rotate(dom.Deg(12))).Filter(dom.Brightness(1.1), dom.DropShadow(dom.TextShadow{OffsetY: dom.Px(4), Blur: dom.Px(6), Color: dom.RGBA(0x00000033)})), dom.Span().Text("Hover this card").GroupHover(func(s dom.Style) dom.Style { return s.TextColor(dom.Blue) }))
	return dom.Section().MaxW(dom.Px(960)).Mx6().My8().FontSans().Flex().FlexCol().Gap6().ContainerInlineSize().
		Animate(dom.Animation{Frames: fade, Duration: 350 * time.Millisecond, Timing: dom.EaseOut, Fill: dom.FillBoth}).MotionReduce(func(s dom.Style) dom.Style { return s.AnimateNone() }).
		Children(dom.H2().Text("Typed styles").M0().TextSize(dom.ClampLength(dom.Px(24), dom.Vw(3), dom.Px(36))).FontSemibold(),
			dom.P().Text("Resize the window. Tab to the button. Hover the cards. All styles below use typed Go values.").M0().LeadingRelaxed().TextColor(dom.Gray),
			dom.Div().Grid().GridCols(1).Gap4().SM(func(s dom.Style) dom.Style { return s.GridCols(2) }).LG(func(s dom.Style) dom.Style { return s.GridCols(3) }).Children(first, second, third),
			dom.Div().Apply(card).ContainerMin(dom.Px(500), func(s dom.Style) dom.Style { return s.P8().Bg(dom.RGB(0xeff6ff)) }).Children(dom.P().Text("This panel follows the container width.").M0().LeadingNormal()),
		)
}
