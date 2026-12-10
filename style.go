//go:build js && wasm

package dom

import (
	"strconv"
	"strings"
)

func (e Element) css(name, value string) Element {
	e.value.Get("style").Call("setProperty", name, value)
	return e
}

// UnsafeCSS is the explicit escape hatch for CSS not covered by the typed API.
func (e Element) UnsafeCSS(name, value string) Element { return e.css(name, value) }
func (e Element) GetCSS(name string) string {
	return e.value.Get("style").Call("getPropertyValue", name).String()
}
func (e Element) RemoveCSS(name string) Element {
	e.value.Get("style").Call("removeProperty", name)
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

func (e Element) Flex() Element           { return e.css("display", "flex") }
func (e Element) InlineFlex() Element     { return e.css("display", "inline-flex") }
func (e Element) Grid() Element           { return e.css("display", "grid") }
func (e Element) Block() Element          { return e.css("display", "block") }
func (e Element) Hidden() Element         { return e.css("display", "none") }
func (e Element) FlexCol() Element        { return e.css("flex-direction", "column") }
func (e Element) FlexRow() Element        { return e.css("flex-direction", "row") }
func (e Element) FlexColReverse() Element { return e.css("flex-direction", "column-reverse") }
func (e Element) FlexRowReverse() Element { return e.css("flex-direction", "row-reverse") }
func (e Element) FlexWrap() Element       { return e.css("flex-wrap", "wrap") }
func (e Element) FlexNowrap() Element     { return e.css("flex-wrap", "nowrap") }
func (e Element) Flex1() Element          { return e.css("flex", "1 1 0%") }
func (e Element) FlexAuto() Element       { return e.css("flex", "1 1 auto") }
func (e Element) FlexNone() Element       { return e.css("flex", "none") }
func (e Element) FlexGrow(value float64) Element {
	if value < 0 {
		panic("dom: negative flex grow")
	}
	return e.css("flex-grow", number(value))
}
func (e Element) FlexShrink(value float64) Element {
	if value < 0 {
		panic("dom: negative flex shrink")
	}
	return e.css("flex-shrink", number(value))
}
func (e Element) Basis(value Dimension) Element { return e.css("flex-basis", value.String()) }
func (e Element) ItemsCenter() Element          { return e.css("align-items", "center") }
func (e Element) ItemsStart() Element           { return e.css("align-items", "flex-start") }
func (e Element) ItemsEnd() Element             { return e.css("align-items", "flex-end") }
func (e Element) ItemsStretch() Element         { return e.css("align-items", "stretch") }
func (e Element) ItemsBaseline() Element        { return e.css("align-items", "baseline") }
func (e Element) JustifyCenter() Element        { return e.css("justify-content", "center") }
func (e Element) JustifyBetween() Element       { return e.css("justify-content", "space-between") }
func (e Element) JustifyStart() Element         { return e.css("justify-content", "flex-start") }
func (e Element) JustifyEnd() Element           { return e.css("justify-content", "flex-end") }
func (e Element) JustifyAround() Element        { return e.css("justify-content", "space-around") }
func (e Element) JustifyEvenly() Element        { return e.css("justify-content", "space-evenly") }
func (e Element) SelfCenter() Element           { return e.css("align-self", "center") }
func (e Element) SelfStart() Element            { return e.css("align-self", "flex-start") }
func (e Element) SelfEnd() Element              { return e.css("align-self", "flex-end") }
func (e Element) SelfStretch() Element          { return e.css("align-self", "stretch") }

func tracks(count int) string {
	if count < 1 {
		panic("dom: grid track count must be positive")
	}
	return "repeat(" + strconv.Itoa(count) + ", minmax(0, 1fr))"
}
func (e Element) GridCols(count int) Element { return e.css("grid-template-columns", tracks(count)) }
func (e Element) GridRows(count int) Element { return e.css("grid-template-rows", tracks(count)) }
func (e Element) ColSpan(count int) Element {
	if count < 1 {
		panic("dom: column span must be positive")
	}
	return e.css("grid-column", "span "+strconv.Itoa(count)+" / span "+strconv.Itoa(count))
}
func (e Element) RowSpan(count int) Element {
	if count < 1 {
		panic("dom: row span must be positive")
	}
	return e.css("grid-row", "span "+strconv.Itoa(count)+" / span "+strconv.Itoa(count))
}
func (e Element) ColSpanFull() Element { return e.css("grid-column", "1 / -1") }
func (e Element) RowSpanFull() Element { return e.css("grid-row", "1 / -1") }

func (e Element) positive(name string, value DefiniteLength) Element {
	validateNonnegative(value)
	return e.css(name, value.String())
}
func (e Element) Gap(value DefiniteLength) Element  { return e.positive("gap", value) }
func (e Element) GapX(value DefiniteLength) Element { return e.positive("column-gap", value) }
func (e Element) GapY(value DefiniteLength) Element { return e.positive("row-gap", value) }
func (e Element) P(value DefiniteLength) Element    { return e.positive("padding", value) }
func (e Element) Px(value DefiniteLength) Element   { return e.Pl(value).Pr(value) }
func (e Element) Py(value DefiniteLength) Element   { return e.Pt(value).Pb(value) }
func (e Element) Pt(value DefiniteLength) Element   { return e.positive("padding-top", value) }
func (e Element) Pr(value DefiniteLength) Element   { return e.positive("padding-right", value) }
func (e Element) Pb(value DefiniteLength) Element   { return e.positive("padding-bottom", value) }
func (e Element) Pl(value DefiniteLength) Element   { return e.positive("padding-left", value) }
func (e Element) M(value Dimension) Element         { return e.css("margin", value.String()) }
func (e Element) Mx(value Dimension) Element        { return e.Ml(value).Mr(value) }
func (e Element) My(value Dimension) Element        { return e.Mt(value).Mb(value) }
func (e Element) Mt(value Dimension) Element        { return e.css("margin-top", value.String()) }
func (e Element) Mr(value Dimension) Element        { return e.css("margin-right", value.String()) }
func (e Element) Mb(value Dimension) Element        { return e.css("margin-bottom", value.String()) }
func (e Element) Ml(value Dimension) Element        { return e.css("margin-left", value.String()) }
func (e Element) MxAuto() Element                   { return e.Mx(Auto()) }
func (e Element) MyAuto() Element                   { return e.My(Auto()) }

func (e Element) W(value Dimension) Element         { return e.css("width", value.String()) }
func (e Element) H(value Dimension) Element         { return e.css("height", value.String()) }
func (e Element) MinW(value DefiniteLength) Element { return e.positive("min-width", value) }
func (e Element) MinH(value DefiniteLength) Element { return e.positive("min-height", value) }
func (e Element) MaxW(value DefiniteLength) Element { return e.positive("max-width", value) }
func (e Element) MaxH(value DefiniteLength) Element { return e.positive("max-height", value) }
func (e Element) Size(value Dimension) Element      { return e.W(value).H(value) }
func (e Element) WFull() Element                    { return e.W(Percent(100)) }
func (e Element) HFull() Element                    { return e.H(Percent(100)) }
func (e Element) SizeFull() Element                 { return e.Size(Percent(100)) }
func (e Element) WAuto() Element                    { return e.W(Auto()) }
func (e Element) HAuto() Element                    { return e.H(Auto()) }
func (e Element) WScreen() Element                  { return e.W(Vw(100)) }
func (e Element) HScreen() Element                  { return e.H(Vh(100)) }
func (e Element) MaxWNone() Element                 { return e.css("max-width", "none") }
func (e Element) MaxHNone() Element                 { return e.css("max-height", "none") }
func (e Element) AspectRatio(value float64) Element {
	if value <= 0 {
		panic("dom: aspect ratio must be positive")
	}
	return e.css("aspect-ratio", number(value))
}
func (e Element) AspectSquare() Element { return e.AspectRatio(1) }
func (e Element) AspectVideo() Element  { return e.css("aspect-ratio", "16 / 9") }

func (e Element) Bg(value Color) Element                { return e.css("background-color", value.String()) }
func (e Element) TextColor(value Color) Element         { return e.css("color", value.String()) }
func (e Element) TextSize(value DefiniteLength) Element { return e.positive("font-size", value) }
func (e Element) FontWeight(value FontWeight) Element {
	if value < 1 || value > 1000 {
		panic("dom: font weight must be between 1 and 1000")
	}
	return e.css("font-weight", strconv.Itoa(int(value)))
}
func (e Element) FontNormal() Element   { return e.FontWeight(WeightNormal) }
func (e Element) FontMedium() Element   { return e.FontWeight(WeightMedium) }
func (e Element) FontSemibold() Element { return e.FontWeight(WeightSemibold) }
func (e Element) FontBold() Element     { return e.FontWeight(WeightBold) }
func (e Element) TextXS() Element       { return e.TextSize(Rem(0.75)) }
func (e Element) TextSM() Element       { return e.TextSize(Rem(0.875)) }
func (e Element) TextBase() Element     { return e.TextSize(Rem(1)) }
func (e Element) TextLG() Element       { return e.TextSize(Rem(1.125)) }
func (e Element) TextXL() Element       { return e.TextSize(Rem(1.25)) }
func (e Element) Text2XL() Element      { return e.TextSize(Rem(1.5)) }
func (e Element) TextCenter() Element   { return e.css("text-align", "center") }
func (e Element) TextLeft() Element     { return e.css("text-align", "left") }
func (e Element) TextRight() Element    { return e.css("text-align", "right") }
func (e Element) Truncate() Element {
	return e.OverflowHidden().css("text-overflow", "ellipsis").css("white-space", "nowrap")
}

func (e Element) Rounded(value DefiniteLength) Element { return e.positive("border-radius", value) }
func (e Element) RoundedNone() Element                 { return e.Rounded(Px(0)) }
func (e Element) RoundedXS() Element                   { return e.Rounded(Px(2)) }
func (e Element) RoundedSM() Element                   { return e.Rounded(Px(4)) }
func (e Element) RoundedMD() Element                   { return e.Rounded(Px(6)) }
func (e Element) RoundedLG() Element                   { return e.Rounded(Px(8)) }
func (e Element) RoundedXL() Element                   { return e.Rounded(Px(12)) }
func (e Element) Rounded2XL() Element                  { return e.Rounded(Px(16)) }
func (e Element) Rounded3XL() Element                  { return e.Rounded(Px(24)) }
func (e Element) RoundedFull() Element                 { return e.Rounded(Px(9999)) }
func (e Element) Border(value Length) Element          { return e.positive("border-width", value).BorderSolid() }
func (e Element) BorderColor(value Color) Element      { return e.css("border-color", value.String()) }
func (e Element) BorderSolid() Element                 { return e.css("border-style", "solid") }
func (e Element) BorderDashed() Element                { return e.css("border-style", "dashed") }
func (e Element) BorderDotted() Element                { return e.css("border-style", "dotted") }
func (e Element) BorderNone() Element                  { return e.css("border-style", "none") }
func (e Element) Border1() Element                     { return e.Border(Px(1)) }
func (e Element) Border2() Element                     { return e.Border(Px(2)) }

func (e Element) Shadow(shadows ...BoxShadow) Element {
	if len(shadows) == 0 {
		return e.ShadowNone()
	}
	values := make([]string, len(shadows))
	for i, shadow := range shadows {
		values[i] = shadow.String()
	}
	return e.css("box-shadow", strings.Join(values, ", "))
}
func (e Element) ShadowNone() Element { return e.css("box-shadow", "none") }
func (e Element) ShadowSM() Element {
	return e.Shadow(BoxShadow{OffsetY: Px(1), Blur: Px(2), Color: RGBA(0x0000000d)})
}
func (e Element) ShadowMD() Element {
	return e.Shadow(BoxShadow{OffsetY: Px(4), Blur: Px(6), Spread: Px(-1), Color: RGBA(0x0000001a)}, BoxShadow{OffsetY: Px(2), Blur: Px(4), Spread: Px(-2), Color: RGBA(0x0000001a)})
}
func (e Element) ShadowLG() Element {
	return e.Shadow(BoxShadow{OffsetY: Px(10), Blur: Px(15), Spread: Px(-3), Color: RGBA(0x0000001a)}, BoxShadow{OffsetY: Px(4), Blur: Px(6), Spread: Px(-4), Color: RGBA(0x0000001a)})
}
func (e Element) ShadowXL() Element {
	return e.Shadow(BoxShadow{OffsetY: Px(20), Blur: Px(25), Spread: Px(-5), Color: RGBA(0x0000001a)}, BoxShadow{OffsetY: Px(8), Blur: Px(10), Spread: Px(-6), Color: RGBA(0x0000001a)})
}

func (e Element) Relative() Element                   { return e.css("position", "relative") }
func (e Element) Absolute() Element                   { return e.css("position", "absolute") }
func (e Element) Fixed() Element                      { return e.css("position", "fixed") }
func (e Element) Sticky() Element                     { return e.css("position", "sticky") }
func (e Element) Inset(value Dimension) Element       { return e.css("inset", value.String()) }
func (e Element) Top(value Dimension) Element         { return e.css("top", value.String()) }
func (e Element) Right(value Dimension) Element       { return e.css("right", value.String()) }
func (e Element) Bottom(value Dimension) Element      { return e.css("bottom", value.String()) }
func (e Element) Left(value Dimension) Element        { return e.css("left", value.String()) }
func (e Element) ZIndex(value int) Element            { return e.css("z-index", strconv.Itoa(value)) }
func (e Element) Overflow(value OverflowMode) Element { return e.css("overflow", value.String()) }
func (e Element) OverflowHidden() Element             { return e.Overflow(OverflowHidden) }
func (e Element) OverflowAuto() Element               { return e.Overflow(OverflowAuto) }
func (e Element) OverflowScroll() Element             { return e.Overflow(OverflowScroll) }
func (e Element) Opacity(value float64) Element {
	number(value)
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	return e.css("opacity", number(value))
}
func (e Element) Cursor(value CursorKind) Element { return e.css("cursor", value.String()) }
func (e Element) CursorPointer() Element          { return e.Cursor(CursorPointer) }
func (e Element) CursorDefault() Element          { return e.Cursor(CursorDefault) }
func (e Element) CursorNotAllowed() Element       { return e.Cursor(CursorNotAllowed) }
